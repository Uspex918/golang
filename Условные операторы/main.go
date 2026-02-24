package main

import "fmt"

// func main() {
// 	score := 35

// 	if score > 10 {
// 		if score > 15 {
// 			fmt.Println("Ты мега-красавчик!")
// 		} else {
// 			fmt.Println("Ты красавчик!")
// 		}
// 	} else {
// 		fmt.Println("Тебе нужно еще многому научится")
// 	}
// 	fmt.Println("Спасибо за использование нашей игры. Возвращаетесь снова!")

// 	if score > 15 {
// 		fmt.Println("Ты мега-красавчик!")
// 	} else if score > 10 {
// 		fmt.Println("Ты красавчик!")
// 	} else {
// 		fmt.Println("Тебе нужно еще многому научится")
// 	}

// 	switch {
// 	case score > 15:
// 		fmt.Println("Ты мега-красавчик!")
// 	case score > 10:
// 		fmt.Println("Ты красавчик!")
// 	default:
// 		fmt.Println("Тебе нужно еще многому научится")
// 	}

// }

// func main() {
// 	score := 21

// 	switch {
// 	case score == 12:
// 		fmt.Println("Дюжина")
// 	case score == 21:
// 		fmt.Println("Очко!")
// 	case score == 50:
// 		fmt.Println("Yes, it's 50")
// 	case score > 50:
// 		fmt.Println("Yes, it's more then 50")
// 	case score < 12:
// 		fmt.Println("Yes, it's less then 12")
// 	case score > 12 && score < 21:
// 		fmt.Println("Yes, it's middle of 12 and 21")
// 	case score > 21 && score < 50:
// 		fmt.Println("Yes, it's middle of 21 and 50")
// 	default:
// 		fmt.Println("No one categroy")
// 	}

// 	if score == 12 {
// 		fmt.Println("12")
// 	} else if score == 21 {
// 		fmt.Println("21")
// 	} else if score == 50 {
// 		fmt.Println("50")
// 	} else {
// 		fmt.Println("Ты не попал")
// 	}

// }

func main() {
	// subscribed := false

	// if subscribed {
	// 	fmt.Println("You'r sub, thank you")
	// } else {
	// 	fmt.Println("Please, subscribe my channel!")
	// }

	number := 33

	ravno5 := number == 5
	bolshe12 := number > 12

	if ravno5 {
		fmt.Println("number равно 5")
	}

	if bolshe12 {
		fmt.Println("Больше 12!")
	}

	fmt.Println(ravno5)
	fmt.Println(bolshe12)

	main2(12)
	sub()
}

func main2(f int) {
	score := f

	if score < 5 || score > 16 {
		fmt.Println("Петушинная зона")
	} else {
		fmt.Println("Good!")
	}
	checkScore(score)

}

func checkScore(score int) {
	if score < 5 || score > 16 {
		fmt.Println("Петушинная зона")
	} else {
		fmt.Println("Good!")
	}

	if score > 8 && score < 15 {
		fmt.Println("Ты попал в яблочко!")
	} else if score > 5 && score < 9 || score > 14 && score < 17 {
		fmt.Println("ты попал в серую зону")
	} else {
		fmt.Println("Ты не попал")
	}
}

func sub() {
	subscribed := false

	if subscribed {

	} else {
		fmt.Println("Подпишись")
	}

	if !subscribed {
		fmt.Println("Да подпишись ты уже")
	}
}
