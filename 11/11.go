package main

import (
	"fmt"
	"sort"
	"strings"
)

func findAnagrams(words []string) map[string][]string {
	anagramGroups := make(map[string][]string)

	firstWord := make(map[string]string)

	for _, word := range words {
		lower := strings.ToLower(word)

		canonical := sortString(lower)

		if _, exists := firstWord[canonical]; !exists {
			firstWord[canonical] = lower
		}

		anagramGroups[canonical] = append(anagramGroups[canonical], lower)
	}

	result := make(map[string][]string)

	for canonical, group := range anagramGroups {
		if len(group) < 2 {
			continue
		}

		uniqueGroup := removeDuplicates(group)
		sort.Strings(uniqueGroup)

		key := firstWord[canonical]
		result[key] = uniqueGroup
	}

	return result
}

func sortString(s string) string {
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})
	return string(runes)
}

func removeDuplicates(words []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, word := range words {
		if !seen[word] {
			seen[word] = true
			result = append(result, word)
		}
	}

	return result
}

func main() {
	words := []string{"пятак", "пятка", "тяпка", "листок", "слиток", "столик", "стол"}

	result := findAnagrams(words)

	fmt.Println("Найденные множества анаграмм:")
	for key, anagrams := range result {
		fmt.Printf("%q: %v\n", key, anagrams)
	}
}
