package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Config struct {
	column        int
	numeric       bool
	reverse       bool
	unique        bool
	month         bool
	ignoreSpaces  bool
	checkSorted   bool
	humanReadable bool
}

type Line struct {
	original string
	key      string
}

var monthMap = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

func main() {
	cfg := parseFlags()

	lines, err := readLines(flag.Args())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	if cfg.checkSorted {
		if !isSorted(lines, cfg) {
			fmt.Println("sort: disorder detected")
			os.Exit(1)
		}
		os.Exit(0)
	}

	sortLines(lines, cfg)

	if cfg.unique {
		lines = removeDuplicates(lines)
	}

	for _, line := range lines {
		fmt.Println(line.original)
	}
}

func parseFlags() *Config {
	cfg := &Config{}

	flag.IntVar(&cfg.column, "k", 0, "sort by column number (1-indexed)")
	flag.BoolVar(&cfg.numeric, "n", false, "sort numerically")
	flag.BoolVar(&cfg.reverse, "r", false, "reverse sort order")
	flag.BoolVar(&cfg.unique, "u", false, "output only unique lines")
	flag.BoolVar(&cfg.month, "M", false, "sort by month name")
	flag.BoolVar(&cfg.ignoreSpaces, "b", false, "ignore trailing blanks")
	flag.BoolVar(&cfg.checkSorted, "c", false, "check if input is sorted")
	flag.BoolVar(&cfg.humanReadable, "h", false, "sort human-readable numbers (K, M, G)")

	flag.Parse()

	return cfg
}

func readLines(files []string) ([]Line, error) {
	var lines []Line

	if len(files) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines = append(lines, Line{original: scanner.Text()})
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
	} else {
		for _, filename := range files {
			file, err := os.Open(filename)
			if err != nil {
				return nil, err
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				lines = append(lines, Line{original: scanner.Text()})
			}
			if err := scanner.Err(); err != nil {
				return nil, err
			}
		}
	}

	return lines, nil
}

func extractKey(line string, cfg *Config) string {
	key := line

	if cfg.ignoreSpaces {
		key = strings.TrimRight(key, " \t")
	}

	if cfg.column > 0 {
		fields := strings.Split(key, "\t")
		if cfg.column <= len(fields) {
			key = fields[cfg.column-1]
		} else {
			key = ""
		}
	}

	return key
}

func sortLines(lines []Line, cfg *Config) {
	for i := range lines {
		lines[i].key = extractKey(lines[i].original, cfg)
	}

	sort.SliceStable(lines, func(i, j int) bool {
		result := compareLine(lines[i], lines[j], cfg)
		if cfg.reverse {
			return !result
		}
		return result
	})
}

func compareLine(a, b Line, cfg *Config) bool {
	keyA := a.key
	keyB := b.key

	if cfg.numeric {
		numA, errA := strconv.ParseFloat(keyA, 64)
		numB, errB := strconv.ParseFloat(keyB, 64)

		if errA == nil && errB == nil {
			return numA < numB
		}
	}

	if cfg.humanReadable {
		sizeA := parseHumanReadable(keyA)
		sizeB := parseHumanReadable(keyB)
		return sizeA < sizeB
	}

	if cfg.month {
		monthA := parseMonth(keyA)
		monthB := parseMonth(keyB)
		if monthA != 0 && monthB != 0 {
			return monthA < monthB
		}
	}

	return keyA < keyB
}

func parseHumanReadable(s string) float64 {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return 0
	}

	multiplier := 1.0
	lastChar := s[len(s)-1]

	switch lastChar {
	case 'K', 'k':
		multiplier = 1024
		s = s[:len(s)-1]
	case 'M', 'm':
		multiplier = 1024 * 1024
		s = s[:len(s)-1]
	case 'G', 'g':
		multiplier = 1024 * 1024 * 1024
		s = s[:len(s)-1]
	case 'T', 't':
		multiplier = 1024 * 1024 * 1024 * 1024
		s = s[:len(s)-1]
	}

	num, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}

	return num * multiplier
}

func parseMonth(s string) int {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) >= 3 {
		s = s[:3]
	}
	return monthMap[s]
}

func removeDuplicates(lines []Line) []Line {
	if len(lines) == 0 {
		return lines
	}

	unique := []Line{lines[0]}
	for i := 1; i < len(lines); i++ {
		if lines[i].original != lines[i-1].original {
			unique = append(unique, lines[i])
		}
	}

	return unique
}

func isSorted(lines []Line, cfg *Config) bool {
	if len(lines) <= 1 {
		return true
	}

	for i := range lines {
		lines[i].key = extractKey(lines[i].original, cfg)
	}

	for i := 1; i < len(lines); i++ {
		result := compareLine(lines[i-1], lines[i], cfg)
		if cfg.reverse {
			result = !result
		}
		if !result && lines[i-1].key != lines[i].key {
			return false
		}
	}

	return true
}
