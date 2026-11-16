package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Book struct {
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	Pages    int     `json:"pages"`
	Price    float64 `json:"price,omitempty"`
	Internal string  `json:"-"`
}
type Employee struct {
	Name   string
	Salary int
}
type Manager struct {
	Employee
	Name string
	Team []string
}
type User struct {
	Name     string
	Age      int
	Email    string
	Password string
}
type UserResponse struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func NewUserResponse(u User) UserResponse {
	return UserResponse{
		Name:  u.Name,
		Age:   u.Age,
		Email: u.Email,
	}
}
func NewUser(name string, age int, email, password string) (*User, error) {
	hasAt := strings.Contains(email, "@")
	if name == "" && age <= 0 && password == "" {
		return nil, fmt.Errorf("invalid name or age")
	} else if !hasAt {
		return nil, fmt.Errorf("invalid email")
	}
	return &User{Name: name, Age: age, Email: email, Password: password}, nil
}
func main() {
	//1
	var b Book
	fmt.Println(b)
	fmt.Printf("%+v\n", b)
	//2
	b = Book{
		Title:  "Go Programming Language",
		Author: "John Doe",
		Pages:  10,
		Price:  3.99,
	}
	fmt.Printf("%+v\n ", b)
	//b = Book{"Java: Cup Language", "Josh Doe", 20, 6.99}
	fmt.Printf("%+v\n", b)
	newBook := new(Book)
	fmt.Printf("%+v -- %T\n", newBook, newBook)
	//3
	b = Book{
		Title: "IT",
		Pages: 1000000,
	}
	fmt.Printf("%+v\n", b)
	//4
	p := &Book{
		Price:  8.99,
		Author: "Jane Doe",
	}
	fmt.Printf("%+v\n", p.Price)
	p.Price = 9.99
	fmt.Printf("%+v\n", p)
	//5
	book := &Book{
		Title:  "Fight Club",
		Author: "Chuck Palahniuk",
		Pages:  70000,
		Price:  12.99,
	}
	fmt.Printf("%+v\n", book)
	applyDiscount(book, 20)
	fmt.Printf("%.2f\n", book.Price)
	//6
	fmt.Printf("%+v\n", book)
	applyDiscountByValue(*book, 20)
	fmt.Printf("%.2f\n", book.Price)
	// 7
	fmt.Println(book.Summary())
	book.ApplyDiscount(20)
	fmt.Printf("%.2f\n", book.Price)
	fmt.Println(book.IsLong())
	//8
	items := []Book{{
		Title:  "Go Programming Language",
		Author: "John Doe",
		Pages:  10,
		Price:  23.99,
	},
		{
			Title:  "Java Programming Language",
			Author: "Jane Doe",
			Pages:  45,
			Price:  12.99,
		}}
	for i, _ := range items {
		items[i].ApplyDiscount(10)
	}
	for _, item := range items {
		fmt.Printf("%s: %.2f\n", item.Title, item.Price)
	}
	//9
	m := &Manager{
		Employee: Employee{
			Name:   "Jane Doe",
			Salary: 2500,
		},
		Team: []string{
			"Jane Doe",
			"Jack Doe",
			"Tom Doe",
		},
	}
	fmt.Printf("%+v\n", m.Team)
	fmt.Printf("%+v\n", m.Employee.Name)
	//10
	fmt.Println(m.Info())
	//11
	m = &Manager{
		Employee: Employee{
			Name:   "Tom Doe",
			Salary: 2500,
		},
		Name: "Jane Doe",
		Team: []string{"Jane Doe", "Jack Doe", "Chris Doe"},
	}
	fmt.Printf("%+v\n", m)
	//12
	m = &Manager{
		Team: []string{"Jane Doe", "Jack Doe", "Chris Doe"},
	}
	e := &Employee{
		Name:   "Tom Doe",
		Salary: 5500,
	}
	fmt.Println(pay(*e, *m))
	//13-14
	book = &Book{
		Title:    "Harry Potter",
		Author:   "J. K. Rowling",
		Pages:    100000,
		Price:    0.0,                // ain't count
		Internal: "check this field", // ain't count
	}
	data, err := json.Marshal(book)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(data))
	//15
	err = json.Unmarshal([]byte(data), &book)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(book)
	//16
	user := User{Name: "Vitalik", Age: 21, Email: "ukvitaly7@gmail.com", Password: "123456"}
	data, err = json.Marshal(NewUserResponse(user))
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(data))
	//17
	nick, err := NewUser("Vit", 21, "qwe13@gmail.com", "123456")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(nick)

}
func applyDiscount(b *Book, discount float64) {
	b.Price = b.Price * (1 - discount/100)
}
func applyDiscountByValue(b Book, discount float64) {
	b.Price = b.Price * (1 - discount/100)
}
func (b Book) Summary() string {
	return fmt.Sprintf("%s — %s (%d стр.)", b.Title, b.Author, b.Pages)
}
func (b *Book) ApplyDiscount(discount float64) {
	b.Price = b.Price * (1 - discount/100)
}
func (b Book) IsLong() bool {
	if b.Pages >= 500 {
		return true
	}
	return false
}
func (m Manager) Info() string {
	return fmt.Sprintf("Name: %s, Salary: %d, Team: %s", m.Name, m.Salary, m.Team)
}
func pay(e Employee, m Manager) string {
	return fmt.Sprintf("%s -- %d", m.Info(), e.Salary)
}
