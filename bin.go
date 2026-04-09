package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

func Bin(bin string) string {
	fields := strings.Fields(bin)

	for i := 0; i < len(fields); i++ {
		if fields[i] == "(bin)" {
			decimal, err := strconv.ParseInt(fields[i-1], 2, 64)
			if err != nil {
				log.Fatal(err)
			}
			fields[i-1] = fmt.Sprint(decimal)
			fields = append(fields[:i], fields[i+1:]...)
			i--
		}
	}
	return strings.Join(fields, " ")
}
