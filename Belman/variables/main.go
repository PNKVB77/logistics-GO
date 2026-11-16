package main

import "fmt"

var age int = 21
var name string = "Vit"
var height float64 = 1.73
var hasJob bool

const (
	host    = "127.0.0.1"
	port    = "8080"
	sslmode = "disable"
	driver  = "postgres"
)

// type inteference
var weight = 50
var lastname = "Busha"

func main() {
	//driver = "mysql" // cannot assign
	fmt.Println(age, name, height, hasJob)
	fmt.Println(weight, lastname)

	age := 20
	fmt.Println(age)
	age = 23
	fmt.Println(age)

	var futureText string
	fmt.Println(futureText)
	futureText = "Some text"
	fmt.Println(futureText)

	fmt.Println(host, port, sslmode, driver)

	x, y, z := 100, 200, 3.14
	fmt.Println(x, y, z)

	a, b := 100, 200
	a, b = b, a
	fmt.Println(a, b)

	fmt.Println(hasJob, futureText, height)
}
