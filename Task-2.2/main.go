package main

import (
	"fmt"
	"unicode"
)

func palindromCheck(s string) bool {
	var cleaned []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cleaned = append(cleaned, unicode.ToLower(r))
		}
	}

	left, right := 0, len(cleaned)-1
	for left < right {
		if cleaned[left] != cleaned[right] {
			return false
		}
		left++
		right--
	}

	return true
}

func main() {
	examples := []string{
		"Racecar",
		"A man, a plan, a canal, Panama",
		"Hello, world!",
	}

	for _, text := range examples {
		fmt.Printf("%q -> %v\n", text, palindromCheck(text))
	}
}
