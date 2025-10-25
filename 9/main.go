package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func StringUnpackage(s string) (string, error) {
	var result string
	var prev rune
	for idx, i := range s {
		if !unicode.IsDigit(i) {
			prev = i

			if idx == len(s)-1 || !unicode.IsDigit(rune(s[idx+1])) {
				result += string(i)
			}
		} else {
			if idx == 0 {
				return "", fmt.Errorf("строка не должна начинаться с цифры")
			}
			x, err := strconv.Atoi(string(i))
			if err != nil {
				return "", err
			}

			for j := 0; j < x; j++ {
				result += string(prev)
			}
		}
	}
	return result, nil
}

func main() {
	str := "a12b45"
	outs, err := StringUnpackage(str)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Print(outs)
}
