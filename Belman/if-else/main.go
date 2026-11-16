package main

import "fmt"

func main() {
	age := 16
	if age >= 18 {
		fmt.Println("Adult")
	}

	temperature := 21
	if temperature > 20 {
		fmt.Println("It's hot")
	} else {
		fmt.Println("It's cold")
	}

	score := 40
	if score >= 80 {
		fmt.Println("Champion")
	} else if score >= 60 {
		fmt.Println("Silver")
	} else if score >= 40 {
		fmt.Println("Bronze")
	} else if score >= 0 {
		fmt.Println("Loser")
	} else {
		fmt.Println("Something's broken")
	}

	if res := multiply(7, 8); res > 50 {
		fmt.Println("Result greater than 50")
	} else {
		fmt.Println("Result less than 50")
	}
	// && + || - compare, ! - change
	var (
		Age         = 18
		hasLincence bool
		isWeekend   = true
		isHoliday   = false
		isBlocked   = true
	)
	if Age > 18 && !hasLincence {
		fmt.Println("Good riding")
	} else {
		fmt.Println("Impossible to ride a vehicle")
	}
	if !isWeekend || isHoliday {
		fmt.Println("Rest")
	} else {
		fmt.Println("Weekday")
	}
	if isBlocked {
		fmt.Println("Unblocked")
	} else {
		fmt.Println("Blocked")
	}

}
func multiply(a, b int) int {
	return a * b
}
