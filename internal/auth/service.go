package auth

import (
	"fmt"
	util "minitask5/internal/utils"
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

func Login(){
	for{
		email := util.ReadString("masukan email: ")
		password := util.ReadString("masukan password: ")
		for _ ,user := range users{
			if user.Email == email && user.Password == password {
				fmt.Print("selamat datang ", user.FirstName)
				util.ReadEnter("tekan Enter untuk dari program keluar program")
				return
			}
		}
		fmt.Println("email atau pasword salah")
		try := util.Confirm("Coba lagi?")
		if !try{
			return
		}
	}
}