package main

import (
	"strings"
)

func Cap(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap)" && i > 0 {
			word[i-1] = strings.Title(word[i-1])
			word = append(word[:i], word[i+1:]...)
			i--
		}
	}
	return strings.Join(word, " ")
}
