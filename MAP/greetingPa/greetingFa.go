package greeting

import (
	"fmt"
)

func SayHello() {
	fmt.Println("Я из пакета greeting файла greetingFa.go")
	j := GiveMeInt()
	fmt.Println("from-say-hello", j)
	fmt.Println(GiveMeInt())
}
