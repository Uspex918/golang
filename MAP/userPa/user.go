package userpa

import greeting "map/greetingPa"

type User struct {
	name string
	age  int
}

type Human struct{}

var G = greeting.GiveMeInt()

func NewUser(name string, age int) User {
	if name == "" {
		return User{}
	}
	if age <= 0 || age >= 150 {
		return User{}
	}
	return User{
		name: name,
		age:  age,
	}
}

func (u *User) SetNewName(name string) {
	if name != "" {
		u.name = name
	}
}

func (this *User) SetNewAge(age int) {
	if age > 0 && age < 150 {
		this.age = age
	}
}

func (this *User) GetName() string {
	return this.name
}

func (this *User) GetAge() int {
	return this.age
}
