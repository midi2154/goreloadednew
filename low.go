package main

import (
	"strings"
)

func lower(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(low)" && i > 0 {
			word[i-1] = strings.ToTitle(word[i-1])
			word = append(word[:i], word[i+1:]...)
			i--
		}
	}
	return strings.Join(word, " ")
}
