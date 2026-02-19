package util

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadString(prompt string)string{
	for{
		fmt.Print(prompt)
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

func ReadInt(prompt string)int{
	for{
		fmt.Print(prompt)
		var input string
		fmt.Scanln(&input)
		number, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil{
			fmt.Printf("input harus berupa angka")
			continue
		}
		return number
	}
}

func ReadEnter(prompt string){
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
}