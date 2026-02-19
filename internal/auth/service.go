package auth

import (
	"fmt"
	"minitask5/internal/util"
)
var users []User

func Register() {
	firstName := util.ReadString("Nama Depan: ")
	lastName := util.ReadString("Nama belakang: ")
	email := util.ReadString("Email: ")

	var password string

	for {
		inputPassword := util.ReadString("Input Password: ")
		confirmPassword := util.ReadString("Konfirmasi Password: ")

		if inputPassword == confirmPassword {
			password = inputPassword
			break
		}

		fmt.Println("Password tidak sama")
		util.ReadEnter("Tekan enter untuk menginput ulang")
	}

	form := User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Password:  password,
	}
	users = append(users, form)
	fmt.Println("Register berhasil untuk:", form.FirstName)
	fmt.Println(users)
}