package main

import (
	"fmt"
	"math/rand"
)

func main() {
	//1
	number := 78
	if number%2 == 0 {
		fmt.Println("Number is even")
	} else {
		fmt.Println("Number is odd")
	}
	//2
	score := rand.Intn(100)
	if score > 100 || score < 0 {
		fmt.Println("Invalid score")
	} else if score >= 90 {
		fmt.Println(5)
	} else if score >= 75 {
		fmt.Println(4)
	} else if score > 60 {
		fmt.Println(3)
	} else if score < 60 {
		fmt.Println(2)
	}
	//3
	if res, ok := divide(42, 6); !ok {
		fmt.Println(ok)
	} else {
		fmt.Println(res)
	}
	//4
	years := [4]int{1900, 2000, 2024, 2026}
	for _, y := range years {
		if (y%4 == 0 && y%100 != 0) || y%400 == 0 {
			fmt.Println("Year is leap:", y)
		} else {
			fmt.Println("Year isn't leap:", y)
		}
	}
	//5
	var (
		age       = 18
		hasTicket = true
		isVip     bool
	)
	if age >= 18 && hasTicket || !isVip {
		fmt.Println("You have a ticket, welcome")
	} else {
		fmt.Println("You have no ticket")
	}
	//6
	a := true
	b := false
	if a && b {
		fmt.Println("a and b is true")
	} else if a || b {
		fmt.Println("a or b is true")
	} else if !a || b {
		fmt.Println("a and b is false")
	} else if !(a || b) {
		fmt.Println("a or b is false")
	}
	//7
	isBlocked, isAdmin, emailConfirmed := false, false, true
	if isBlocked && isAdmin || emailConfirmed {
		fmt.Println("Welcome")
	}
	//8
	password := "12345678"
	if password == "password" || password == "12345678" {
		fmt.Println("Password is unsecure")
	} else if password == "" && len(password) < 8 {
		fmt.Println("Password must be at least 8 characters")
	} else {
		fmt.Println("Password is OK")
	}
}

func divide(x, y int) (int, bool) {
	var res = x / y
	if y == 0 {
		return 0, false
	}
	return res, true
}
