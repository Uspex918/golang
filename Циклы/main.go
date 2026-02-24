package main

import "fmt"

func main() {
	// b := 0
	// for i := 0; i < 15; i++ {
	// 	c := 0
	// 	fmt.Println("Hello world!", i)
	// 	fmt.Println(b)
	// 	fmt.Println(c)
	// 	c++
	// 	b++
	// 	i++
	// }
	// score := 1
	// fmt.Println("Get Ready")
	// fmt.Println("Счет: ", score)

	// for i := 0; i < 6; i++ {
	// 	fmt.Println("Now truba №", i)

	// 	if i%2 == 0 {
	// 		fmt.Println("👌")
	// 	} else {
	// 		fmt.Println("💕")
	// 	}

	// 	score++
	// 	fmt.Println("Счет: ", score)

	// }

	// fmt.Println(rand.Intn(10) + 5)

	// if rand.Intn(4) == 1 {
	// 	fmt.Println("Это 1")
	// } else {
	// 	fmt.Println("не 1")
	// }

	// for i := 0; i < 5; i++ {
	// 	fmt.Println("Iteration of i: ", i)
	// 	time.Sleep(500 + time.Millisecond)

	// }

	// score := 0
	// for {
	// 	fmt.Println("Пролетаю трубу №: ", score)
	// 	if rand.Intn(33) == 1 {
	// 		fmt.Println("Врезался в трубу 🛴")
	// 		break
	// 	}
	// 	score++
	// 	time.Sleep(500 * time.Millisecond)
	// }
	// fmt.Println("Ваш итоговый счет: ", score, "😉")

	for i := 0; i < 5; i++ {
		fmt.Println("Hello", i)
		if i == 2 {
			break
		}
	}
}
