package main

import "fmt"

func main() {
	outer := "Outer var"
	{
		inner := "Inner var"
		fmt.Println(outer, inner)
	}
	//fmt.Println(outer, inner) // Unresolved reference 'inner'

	x := 7
	fmt.Println(x) // 7
	{
		x := 77
		fmt.Println(x) // 77 -> Shadowing
	}
	fmt.Println(x) // 7
	x = 77
	fmt.Println(x) // 77

	var err error
	if true {
		//res, err := someFunc() // var err и err := не знают друг о друге
	}
	if err != nil {
		fmt.Println(err)
	}
}

func someFunc() {}
