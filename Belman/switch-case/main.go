package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")

	}
	Day := 4
	switch Day {
	case 1, 2, 3, 4, 5:
		fmt.Println("Weekday")
	case 6, 7:
		fmt.Println("Weekend")
	}
	os := runtime.GOOS
	switch os {
	case "darwin":
		fmt.Println("MacOs")
	case "linux":
		fmt.Println("Linux")
	case "windows":
		fmt.Println("Windows")
	default:
		fmt.Println("OS undefined")
	}
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Println("Good morning")
	case hour < 16:
		fmt.Println("Good afternoon")
	case hour <= 21:
		fmt.Println("Good evening")
	default:
		fmt.Println("Good night")
	}
	// tagless switch
	num := 7
	switch {
	case num%2 == 0:
		fmt.Println("It's even")
	case num%2 != 0:
		fmt.Println("It's odd")
	}
	age := 65
	switch {
	case age < 0:
		fmt.Println("Invalid age")
	case age < 13:
		fmt.Println("Child")
	case age >= 13 && age < 18:
		fmt.Println("Teen")
	case age >= 18 && age < 25:
		fmt.Println("Adult")
	case age >= 25 && age < 40:
		fmt.Println("Young")
	case age >= 40 && age < 60:
		fmt.Println("Middle-age")
	case age >= 60 && age < 70:
		fmt.Println("Old")
	case age >= 70:
		fmt.Println("Pensioner")
		// fallthrough
		Num := 2
		switch Num {
		case 1:
			fmt.Println("one")
		case 2:
			fmt.Println("two")
			fallthrough
		case 3:
			fmt.Println("three")
			fallthrough
		default:
			fmt.Println("four")
		}
	}
	// Type Switch (assertion)
	checkType(42)
	checkType("forty-two")
	checkType(42.5)
	checkType(true)

}
func checkType(x any) {
	switch x.(type) {
	case int:
		fmt.Println("int")
	case float64:
		fmt.Println("float64")
	case string:
		fmt.Println("string")
	default:
		fmt.Println("other")
	}
}
