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
	fields    string
	delimiter string
	separated bool
	fieldList []int
}

func main() {
	cfg := parseFlags()
	var err error
	cfg.fieldList, err = parseFields(cfg.fields)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing fields: %v\n", err)
		os.Exit(1)
	}

	if len(cfg.fieldList) == 0 {
		fmt.Fprintf(os.Stderr, "No fields specified\n")
		os.Exit(1)
	}
	if err := processInput(os.Stdin, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.fields, "f", "", "fields to extract (e.g., 1,3-5)")
	flag.StringVar(&cfg.delimiter, "d", "\t", "field delimiter")
	flag.BoolVar(&cfg.separated, "s", false, "only lines with delimiter")

	flag.Parse()

	return cfg
}

func parseFields(spec string) ([]int, error) {
	if spec == "" {
		return nil, fmt.Errorf("empty field specification")
	}

	fieldSet := make(map[int]bool)
	parts := strings.Split(spec, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("invalid range: %s", part)
			}

			start, err := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			if err != nil {
				return nil, fmt.Errorf("invalid range start: %s", rangeParts[0])
			}

			end, err := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err != nil {
				return nil, fmt.Errorf("invalid range end: %s", rangeParts[1])
			}

			if start < 1 || end < 1 {
				return nil, fmt.Errorf("field numbers must be >= 1")
			}

			if start > end {
				return nil, fmt.Errorf("invalid range: start > end")
			}

			for i := start; i <= end; i++ {
				fieldSet[i] = true
			}
		} else {
			num, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid field number: %s", part)
			}

			if num < 1 {
				return nil, fmt.Errorf("field numbers must be >= 1")
			}

			fieldSet[num] = true
		}
	}
	fields := make([]int, 0, len(fieldSet))
	for field := range fieldSet {
		fields = append(fields, field)
	}
	sort.Ints(fields)

	return fields, nil
}

func processInput(input *os.File, cfg *Config) error {
	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		line := scanner.Text()
		if cfg.separated && !strings.Contains(line, cfg.delimiter) {
			continue
		}
		fields := strings.Split(line, cfg.delimiter)
		output := extractFields(fields, cfg.fieldList, cfg.delimiter)
		fmt.Println(output)
	}

	return scanner.Err()
}

func extractFields(fields []string, fieldList []int, delimiter string) string {
	result := []string{}

	for _, fieldNum := range fieldList {
		index := fieldNum - 1

		if index >= 0 && index < len(fields) {
			result = append(result, fields[index])
		}
	}

	return strings.Join(result, delimiter)
}
