package main

import "fmt"

func romanToInt(s string) int {
	for _, c := range s {

		fmt.Println(c)
	}
	return c
}

func main() {
	s := "MCMXCIV"
	fmt.Println(romanToInt(s))
}
