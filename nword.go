package main

import (
	"strconv"
	"strings"
)

func nword(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(up," || word[i] == "(low," || word[i] == "(cap," && i+1 < len(word) {
			word[i+1] = strings.TrimSuffix(word[i+1], ")")
			n, _ := strconv.Atoi(word[i+1])

			for j := i - n; j < i; j++ {
				if word[i] == "(up," {
					word[j] = strings.ToUpper(word[j])
				} else if word[i] == "(low" {
					word[j] = strings.ToLower(word[j])
				} else if word[i] == "(cap," {
					word[j] = strings.Title(word[j])
				}
			}
			word = append(word[:i], word[i+2:]...)
			i--
		}
	}
	return strings.Join(word, " ")
}
