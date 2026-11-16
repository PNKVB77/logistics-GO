package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	//1
	season := 12
	switch season {
	case 12, 1, 2:
		fmt.Println("Winter")
	case 3, 4, 5:
		fmt.Println("Spring")
	case 6, 7, 8:
		fmt.Println("Summer")
	case 9, 10, 11:
		fmt.Println("Fall")
	default:
		fmt.Println("Sorry, it's not a season")
	}
	//2
	a := 42
	b := 6
	var op = a - b
	switch op {
	case a + b:
		fmt.Println("addition", op)
	case a - b:
		fmt.Println("subtraction", op)
	case a * b:
		fmt.Println("multiplication", op)
	case a / b:
		fmt.Println("division", op)

	default:
		fmt.Println("unknown operation")
	}
	//3
	score := rand.Intn(100)
	switch {
	case score < 0 || score > 100:
		fmt.Println("out of range")
	case score >= 90:
		fmt.Println(5)
	case score >= 75:
		fmt.Println(4)
	case score >= 60:
		fmt.Println(3)
	case score < 40:
		fmt.Println(2)
	}
	//4
	switch h := time.Now().Hour(); {
	case h < 12:
		fmt.Println("Good morning! ->", h)
	case h <= 17:
		fmt.Println("Good afternoon! ->", h)
	case h <= 21:
		fmt.Println("Good evening! ->", h)
	default:
		fmt.Println("Good night! ->", h)
	}
	//5
	n := 2
	switch n {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("two")
		fallthrough
	case 3:
		fmt.Println("three")
	}
	//6
	describe(67)
	describe("six-seven")
	describe(true)
	describe([]int{1, 2, 3})
	describe(6.7)
	//7
	colour := "green"
	var isEmergency bool
	switch {
	case isEmergency == true:
		fmt.Println("Emergency")
		break
	case colour == "green":
		fmt.Println("Good to GO!")
	case colour == "yellow":
		fmt.Println("Attention!")
	case colour == "red":
		fmt.Println("Stop!")
	}
	//8
	basePrice := 850
	age := rand.Intn(75)
	if time.Now().Weekday() == time.Wednesday {
		basePrice = basePrice * 80 / 100
	} else {
		fmt.Println(basePrice, "rub")
	}
	switch {
	case age < 6:
		fmt.Println("Free Ticket")
	case age <= 17:
		fmt.Println("Child Ticket")
	case age >= 18:
		fmt.Println("Adult Ticket")
	case age >= 60:
		fmt.Println("Concessionary Ticket")
	}
}
func describe(x any) {
	switch x.(type) {
	case int:
		fmt.Println("Integer:", x)
	case string:
		fmt.Println("String:", x)
	case bool:
		fmt.Println("Boolean:", x)
	case []int:
		fmt.Println("Slice of Integers:", x)
	default:
		fmt.Println("Unknown type:", x)
	}
}
