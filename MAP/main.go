package main

import (
	"fmt"

	userpa "map/userPa"

	alias "github.com/k0kubun/pp"
)

func main() {
	// i := greeting.GiveMeInt()

	// fmt.Println(i)

	// user := userpa.NewUser("John", 35)

	// user.SetNewAge(110)
	// user.SetNewName("Alex")
	// fmt.Println(user)

	// fmt.Println(user.GetAge())
	// fmt.Println(user.GetName())

	// l := userpa.Human{}
	// fmt.Println(l)
	// fmt.Println(userpa.G)
	user := userpa.NewUser("Петя", 35)

	fmt.Println(user)

	alias.Println(user)
}
