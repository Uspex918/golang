package main

import "fmt"

func main() {
	fmt.Println("Я main и я начался")
	defer func() {
		fmt.Println("Я main и я закончился")
	}()
	// hello()
	// foo()
	database()
}

func database() {
	// создать подключение
	defer func() {
		// закрыть подключениие
	}()
	boolean := true

	if boolean {

	} else {

	}

}

// func hello() {
// 	fmt.Println("Я hello и я начался")
// 	defer func() {
// 		fmt.Println("Я hello и я закончился")
// 	}()

// 	fmt.Println("Я функция hello 1")
// 	fmt.Println("Я функция hello 2")
// 	fmt.Println("Я функция hello 3")

// }

// func foo() {
// 	defer func() {
// 		fmt.Println("Defer1")
// 	}()
// 	defer func() {
// 		fmt.Println("Defer2")
// 	}()
// 	defer func() {
// 		fmt.Println("Defer3")
// 	}()
// 	fmt.Println("foo")
// }
