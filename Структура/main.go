package main

import "fmt"

type User struct {
	Name        string
	Age         int
	PhoneNumber string
	IsClose     bool
	Rating      float64
	Func        func() string
}

func (g User) Greeting() {
	fmt.Println("Всем привет!")
	fmt.Println("Меня зовут", g.Name)
	g.Rating = 10.0
	fmt.Println("Мой рейтинг:", g.Rating)
}

func GoodBye(u User) {
	fmt.Println("Всем пока")
	fmt.Println("Меня звали", u.Name)
	fmt.Println("Мой ренйтинг был:", u.Rating)
	u.Rating = 11.0
	fmt.Println("Но я идук к рейтингу:", u.Rating)
}

func main() {
	user := User{
		Name:        "Вася",
		Age:         70,
		PhoneNumber: "+7 (900) 301-17-22",
		IsClose:     true,
		Rating:      6.0,
		Func: func() string {
			return "Я функция!"
		},
	}
	user2 := User{
		Name:   "Jozepf",
		Rating: 9.0,
	}

	user.Greeting()
	user2.Greeting()
	fmt.Println(user.Rating)
	fmt.Println(user2.Rating)
	GoodBye(user)
	GoodBye(user2)
}
