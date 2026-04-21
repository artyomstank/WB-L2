package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Config struct {
	after         int
	before        int
	context       int
	count         bool
	ignoreCase    bool
	invert        bool
	fixed         bool
	lineNumber    bool
	pattern       string
	compiledRegex *regexp.Regexp
}

type Match struct {
	lineNum int
	line    string
}

func main() {
	cfg := parseFlags()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: grep [OPTIONS] PATTERN [FILE...]\n")
		os.Exit(1)
	}

	cfg.pattern = flag.Arg(0)

	if !cfg.fixed {
		flags := ""
		if cfg.ignoreCase {
			flags = "(?i)"
		}
		var err error
		cfg.compiledRegex, err = regexp.Compile(flags + cfg.pattern)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid regex pattern: %v\n", err)
			os.Exit(1)
		}
	}

	if cfg.context > 0 {
		cfg.after = cfg.context
		cfg.before = cfg.context
	}

	files := flag.Args()[1:]
	if len(files) == 0 {
		if err := processInput(os.Stdin, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		for _, filename := range files {
			file, err := os.Open(filename)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", filename, err)
				continue
			}
			if err := processInput(file, cfg); err != nil {
				fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", filename, err)
			}
			file.Close()
		}
	}
}

func parseFlags() *Config {
	cfg := &Config{}

	flag.IntVar(&cfg.after, "A", 0, "print N lines after match")
	flag.IntVar(&cfg.before, "B", 0, "print N lines before match")
	flag.IntVar(&cfg.context, "C", 0, "print N lines of context")
	flag.BoolVar(&cfg.count, "c", false, "print only count of matching lines")
	flag.BoolVar(&cfg.ignoreCase, "i", false, "ignore case")
	flag.BoolVar(&cfg.invert, "v", false, "invert match")
	flag.BoolVar(&cfg.fixed, "F", false, "pattern is a fixed string")
	flag.BoolVar(&cfg.lineNumber, "n", false, "print line numbers")

	flag.Parse()

	return cfg
}

func processInput(input *os.File, cfg *Config) error {
	scanner := bufio.NewScanner(input)
	lines := []string{}

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	matches := findMatches(lines, cfg)

	if cfg.count {
		fmt.Println(len(matches))
		return nil
	}

	linesToPrint := make(map[int]bool)

	for _, match := range matches {
		linesToPrint[match] = true
		for i := match - cfg.before; i < match; i++ {
			if i >= 0 {
				linesToPrint[i] = true
			}
		}
		for i := match + 1; i <= match+cfg.after; i++ {
			if i < len(lines) {
				linesToPrint[i] = true
			}
		}
	}
	printLines(lines, linesToPrint, cfg)
	return nil
}

func findMatches(lines []string, cfg *Config) []int {
	matches := []int{}

	for i, line := range lines {
		isMatch := matchLine(line, cfg)

		if cfg.invert {
			isMatch = !isMatch
		}

		if isMatch {
			matches = append(matches, i)
		}
	}

	return matches
}

func matchLine(line string, cfg *Config) bool {
	if cfg.fixed {
		searchLine := line
		searchPattern := cfg.pattern

		if cfg.ignoreCase {
			searchLine = strings.ToLower(line)
			searchPattern = strings.ToLower(cfg.pattern)
		}

		return strings.Contains(searchLine, searchPattern)
	}
	return cfg.compiledRegex.MatchString(line)
}

func printLines(lines []string, linesToPrint map[int]bool, cfg *Config) {
	lastPrinted := -2

	for i := 0; i < len(lines); i++ {
		if linesToPrint[i] {
			if cfg.before > 0 || cfg.after > 0 || cfg.context > 0 {
				if lastPrinted >= 0 && i > lastPrinted+1 {
					fmt.Println("--")
				}
			}

			if cfg.lineNumber {
				fmt.Printf("%d:%s\n", i+1, lines[i])
			} else {
				fmt.Println(lines[i])
			}

			lastPrinted = i
		}
	}
}
