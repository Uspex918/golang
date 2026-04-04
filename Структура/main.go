package main

import (
	"fmt"
	"math"
)

func roundTo(x float64, digits int) float64 {
	factor := math.Pow(10, float64(digits))
	return math.Round(x*factor) / factor
}

type User struct {
	Name        string
	Age         int
	PhoneNumber string
	IsClose     bool
	Rating      float64
	// Func        func() string
}

func NewUser(
	name string,
	age int,
	phone string,
	isClose bool,
	rating float64,
) User {
	fmt.Println("Валидирую имя")
	if name == "" {
		fmt.Println("Имя не прошло валидацию")
		return User{}
	}
	fmt.Println("Валидирую возраст")

	if age <= 0 || age >= 150 {
		fmt.Println("Возраст не прошел валидацию")
		return User{}
	}
	fmt.Println("Валидирую номер")
	if phone == "" {
		fmt.Println("Номер не прошел валидацию")
		return User{}
	}
	fmt.Println("Валидирую рейтинг")
	if rating < 0.0 || rating > 10.0 {
		fmt.Println("Рейтинг не прошел валидацию")
		return User{}
	}

	return User{
		Name:        name,
		Age:         age,
		PhoneNumber: phone,
		IsClose:     isClose,
		Rating:      rating,
	}
}

func (u *User) changeNameAndAge(name string, age int) {
	if name != "" {
		u.Name = name
	}
	if age > 0 && age < 150 {
		u.Age = age
	}
}

func (u *User) ChangePhoneNumber(newNumber string) {
	if newNumber != "" {
		u.PhoneNumber = newNumber
	}
}

func (u *User) ToggleAccount() {
	u.IsClose = !u.IsClose
}

func (u *User) ToggleRating(rating float64) {
	newRating := roundTo(u.Rating+rating, 1)
	if newRating >= 0.0 && newRating <= 10.0 {
		u.Rating = newRating
	} else {
		fmt.Println("Превышены параметры")
	}
}

func (u User) GetAge() int {
	return u.Age
}

// func (g User) Greeting() {
// 	fmt.Println("Всем привет!")
// 	fmt.Println("Меня зовут", g.Name)
// 	fmt.Println("Мой рейтинг:", g.Rating)
// }

// func (u User) GoodBye() {
// 	fmt.Println("Всем пока")
// 	fmt.Println("Меня звали", u.Name)
// 	fmt.Println("Мой ренйтинг был:", u.Rating)
// 	// fmt.Println("Но я идук к рейтингу:", u.Rating)
// }

// func RatingUP(i *User, rating float64) {
// 	if i.Rating+rating <= 10.0 {
// 		i.Rating += rating
// 		fmt.Println("Прошел валидацию и рейтинг: ", i.Rating)
// 	} else {
// 		fmt.Println("Не прошел валидацию и рейтинг: ", i.Rating)
// 	}
// }

func main() {
	user := NewUser(
		"Игорь",
		149,
		"+7 (900) 301-17-22",
		false,
		7.0,
	)

	// user2 := User{
	// 	Name:   "Jozepf",
	// 	Rating: 9.0,
	//

	// user.Greeting()
	// user2.Greeting()
	// fmt.Println(user.Rating)
	// fmt.Println(user2.Rating)
	// GoodBye(user2)
	// ptr := &user
	// RatingUP(&user, 3.9)
	// user.RatingUP(3.9)
	// user.GoodBye()

	fmt.Println(user)
	user.changeNameAndAge("Антон", 45)
	user.ChangePhoneNumber("+710050505000")
	user.ToggleAccount()
	user.ToggleRating(-5.1)

	fmt.Println(user.GetAge())
	fmt.Println(user)
}
