package auth

import (
	"fmt"
	"minitask5/internal/utils"
)

func AuthUser(){
	for{
		fmt.Println("1. Register")
		fmt.Println("2. Login")
		fmt.Println("3. Forgot Password")
		fmt.Println("99. Exit")
		chose := util.ReadInt("masukan input: ")
		switch chose {
		case 1:
			Register()
		case 2 : 
			Login()
		case 3 :
			ForgotPassword()
		case 99 :
			return
		default:
			fmt.Println("Input tidak sesuai")
			continue
		}
	}
}