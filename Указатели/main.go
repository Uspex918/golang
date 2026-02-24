package main

import (
	"fmt"
)

func main() {
	sss := 100
	ppp := changeName(&sss)
	fmt.Println(ppp)
	fmt.Println(sss)
	fmt.Println(1.2 * 3)

	number := 15
	// ptr := &number
	var ptr *int = &number
	fmt.Println(number)
	fmt.Println(ptr, "указатель")
	if ptr != nil {
		fmt.Println("Разименовывание:", *ptr)
	} else {
		fmt.Println("Получен nil-указатель")
	}
	
}

func changeName(a *int) string {
	str := "hello"
	*a = 5
	fmt.Println("это указатель a", a)
	sss := 1
	ppp := "2string"
	per := foo(&sss, "fraza", &ppp)
	fmt.Println(per)
	return str
	
}

func foo(a *int, b string, c *string) string {
	f := *a * *a
	*a = 7
	fmt.Println(f)
	fmt.Println(a)
	fmt.Println(*a)
	b = "g"
	fmt.Println(b)
	*c = "minteresno"
	return *c
}
