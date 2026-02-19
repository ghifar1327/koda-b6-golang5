package util

import (
	"fmt"
	"strings"
)

func ReadString()string{
	for{
		var input string
		fmt.Scanln(&input)
		input = strings.TrimSpace(input)
		if input == ""{
			fmt.Println("input tidak boleh kosong")
			continue
		}
		return input
	}
}
