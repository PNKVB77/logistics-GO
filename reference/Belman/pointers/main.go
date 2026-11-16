package main

import "fmt"

func main() {
	/*
		& - берет значение по адресу
		* - 1. разыменовывает значение 2. меняет значение
	*/
	n := 47
	ptr := &n
	fmt.Println(ptr)
	fmt.Println(*ptr)

	tryToChange := func(n int) {
		n = 65
		fmt.Println(n) // 2
	}
	changeValue := func(n *int) {
		*n = *n + 1
		fmt.Println(*n) // 4
	}
	num := 64
	fmt.Println(num) // 1
	tryToChange(num)
	fmt.Println(num) // 3
	changeValue(&num)
	fmt.Println(num) // 5
	// new()
	ptr2 := new(int)
	fmt.Println(ptr2, *ptr2)
	*ptr2 = 1
	fmt.Println(*ptr2)
	ptr3 := new(string)
	fmt.Println(ptr3, *ptr3)
	*ptr3 = "Hello World!"
	fmt.Println(*ptr3)
	// nil -> panic!
	var nilPtr *int
	fmt.Println(nilPtr == nil)
	//fmt.Println(*nilPtr, nilPtr == nil) // panic!
	if nilPtr != nil {
		fmt.Println(*nilPtr)
	} else {
		fmt.Println("You can't change the pointer")
	}
}
