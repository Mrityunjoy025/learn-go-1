package main

import (
	"fmt"

	"github.com/Mrityunjoy025/podcast/auth"
	"github.com/Mrityunjoy025/podcast/user"
	"github.com/fatih/color"
)

func main() {
	auth.LoginWithCredentials("codergyan", "secret")
	session := auth.GetSession()
	fmt.Println("session", session)

	user := user.User{
		Email: "user@email.com",
		Name:  "John Doe",
	}

	//fmt.Println(user.Email, user.Name)
	color.Red(user.Email, user.Name)

}
