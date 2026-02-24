package main

import (
	"fmt"
	"strings"
)

var number int = 5

func main() {
	// numberA := 5
	// numberB := 10
	// text := "Привет, земляне!"
	// text2 := "Привет2"

	// square(2)
	// square(5)
	// square(6)
	// waiter("Марк", "курица", 100)
	// waiter("Олег", "вода", 400)
	// waiter("Мария", "рыба", 500)
	// _, numberA, text2 = sum(numberA, numberB, text)
	// fmt.Println(numberA)
	// fmt.Println(text2)
	number *= 5
	sum := sum(1, 5)
	fmt.Println(sum)
	str := str(sum)
	fmt.Println(str)

	square := square(3)
	fmt.Println(square)

	greeting("Георгий")
	fmt.Println(number)

}

// func sum(a int, b int, greeting string) (int, int, string) {
// 	s := a + b
// 	fmt.Println(greeting, "сумма А + Б =", s)
// 	b = 5
// 	return s, b, greeting
// }

// func square(x int) {
// 	fmt.Printf("Мы приняли переменную %v из функции а его кватрад равен %v числу\n", x, x*x)

// }

// func waiter(name string, bludo string, price int) {
// 	fmt.Println("Накрываю на стол!")
// 	fmt.Printf("Привет %v!\n", name)
// 	fmt.Println("Я принял заказ!")
// 	fmt.Printf("Я принес %v!\n", bludo)
// 	fmt.Printf("С вас %v рублей!\n", price)
// 	fmt.Println("")
// }

func sum(a int, b int) bool {
	number /= 7
	if a+b < 10 {
		return false
	} else {
		return true
	}
}

func str(b bool) string {
	subscribed := b

	if subscribed {
		return "Ты подписан на канал!"
	} else {
		return "Ты НЕ подписан на канал!"
	}
}

func square(n int) int {
	s := n * n
	return s
}

func greeting(name string) {
	if strings.TrimSpace(name) == "" {
		fmt.Println("Вы передали пустое имя")
		return
	}
	fmt.Println("Привет, уважаемый", name)
}
