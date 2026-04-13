package main

import (
	"strings"
)

var new = strings.NewReplacer(
	" !!!", "!!!",
	" ...", "... ",
	" !!", "!!",
	" ,", ", ",
	" .", ". ",
	" !", "! ",
	" ?", "? ",
	" ;", "; ",
	" :", ": ",
)

func Punc(s string) string {
	result := new.Replace(s)
	return result
}
