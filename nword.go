package main

import (
	"fmt"
	"strconv"
	"strings"
)

// func nword(s string) string {
// 	word := strings.Fields(s)
// 	for i := 0; i < len(word); i++ {
// 		if word[i] == "(up," || word[i] == "(low," || word[i] == "(cap," && i+1 < len(word) {
// 			word[i+1] = strings.TrimSuffix(word[i+1], ")")
// 			n, _ := strconv.Atoi(word[i+1])

// 			for j := i - n; j < i; j++ {
// 				if word[i] == "(up," {
// 					word[j] = strings.ToUpper(word[j])
// 				} else if word[i] == "(low" {
// 					word[j] = strings.ToLower(word[j])
// 				} else if word[i] == "(cap," {
// 					word[j] = strings.Title(word[j])
// 				}
// 			}
// 			word = append(word[:i], word[i+2:]...)
// 			i--
// 		}
// 	}
// 	return strings.Join(word, " ")
// }

//                         ORRRR
//                         ORRRR

func Nword(s string) string {
	//slice the string
	word := strings.Fields(s)

	//loop through the slice
	for i := 0; i < len(word); i++ {
		//locate the marker ("(up," "(low," "(cap,") as the case maybe.
		//keep in mind that  you splited by white space so (up,6)
		// becomes "(up," and  "6)" since it splitedby white space
		if word[i] == "(up," || word[i] == "(low," || word[i] == "(cap," && i+1 < len(word) {
			//extract the n value by removing what comes after it. from "6)" to "6"
			// since i is "(up," or "(low," or "(cap," to get to "6)" you add 1 which makes it i+1 and its = "6)"
			word[i+1] = strings.TrimSuffix(word[i+1], ")")
			//convert the n value into int because it is a number now but still a string
			num, err := strconv.Atoi(word[i+1])
			if err != nil {
				fmt.Println("Error converting to int")
				return ""
			}
			//loop to apply the n, what the j loop does is that it starts a new loop at i-num
			//  which is the number that will be given. the new loop starts at i and not 0 this time
			// thats why it is j := i - num; j < i;
			for j := i - num; j < i; j++ {
				if word[i] == "(up," {
					word[j] = strings.ToUpper(word[j])
				}
				if word[i] == "(low," {
					word[j] = strings.ToLower(word[j])
				}
				if word[i] == "(cap," {
					word[j] = strings.ToUpper(string(word[j][0])) + strings.ToLower(word[j][1:])
				}
			}
			//append to remove marker
			word = append(word[:i], word[i+2:]...)
			i--
		}
	}
	return strings.Join(word, " ")
}
