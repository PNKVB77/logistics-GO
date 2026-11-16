package main

import (
	"fmt"
	"time"
)

/*
В GO нет классов и наследования, но есть структуры, embedding и композиция + полифонизм интерфейсов (об интерфейсах позже)
*/
type User struct {
	Name     string
	Age      int
	Email    string
	Password string
}

/*
Методы по указателю если: 1) структура большая 2) метод меняет структуру 3) для консистентности данных
Методы по значению если: 1) маленькая 2) не меняет 3) структура должна быть неизменной
*/
type Person struct {
	FirstName string
	LastName  string
	Age       int
}
type Admin struct {
	User
	Level string
}

// Tags
type Product struct {
	ID    int    `json:"id" db:"product_id"`
	Name  string `json:"name" db:"product_name"`
	Price int    `json:"price" db:"product_price"`
}

// Constructor-like
type DB struct {
	Host      string
	Port      string
	Driver    string
	IsRunning bool
}

func (db *DB) NewDB(host, port, driver string, isRunning bool) *DB {
	return &DB{
		Host:      host,
		Port:      port,
		Driver:    driver,
		IsRunning: isRunning,
	}

}

func (p *Person) printFullName() string {
	return fmt.Sprintf("%s %s", p.FirstName, p.LastName)
}
func (p *Person) printAge() int {
	return time.Now().Year() - p.Age
}
func main() {
	var u User
	fmt.Println(u)
	user1 := User{
		Name:     "Vit",
		Age:      21,
		Password: "123456",
		Email:    "qwe13@gmail.com",
	}
	fmt.Println(user1)
	user2 := User{
		Name: "Victoria",
		Age:  20,
	}
	fmt.Println(user2)
	user3 := User{"Kirill", 22, "kirik11@gmail.com", "123456"} // порядок важен!
	fmt.Println(user3)
	user4 := User{
		Name: "Danil",
		Age:  22,
	}
	fmt.Println(user4.Name, user4.Age)
	user4.Age = 23
	fmt.Println(user4.Name, user4.Age)
	user5 := new(User)
	user5.Name = "Kirill"
	fmt.Printf("new(User): %+v\n", *user5)

	incrementAge(&user1)
	fmt.Println(user1.Age)
	fmt.Println(user1) // orig changed

	p := Person{
		FirstName: "Vit",
		LastName:  "Bush",
		Age:       21,
	}
	fmt.Println(p.printFullName())
	fmt.Println(p.printAge())

	admin := Admin{
		User{
			Name:     "admin",
			Age:      22,
			Email:    "446@t.gmail.com",
			Password: "45667768",
		},
		"admin",
	}
	fmt.Println(admin)
	fmt.Println(admin.Password, admin.Level)

	prod := Product{
		ID:    1,
		Name:  "TV",
		Price: 100,
	}
	fmt.Println(prod)
}
func incrementAge(user *User) {
	user.Age++
}
func (u *User) userResponse() {
}
