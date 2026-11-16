package main

import "fmt"

func main() {
	fmt.Println(add())
	fmt.Println(add(2, 3))
	fmt.Println(add(3, 4, 8))
	fmt.Println(add(21, 45, 76, 42))
	fmt.Println(sub(21, 45, 76, 42))
	explain(6, 77, 787, 655)
	// unwrap
	nums := []int{1, 2, 3, 4, 5}
	total := add(nums...)
	fmt.Println(total)

	greeting("hello", "Maria", "Vitaliy", "Kirill")
	greeting("hi", "John")
	greeting("Bonjour")

	printAll(1, 1.1, "One", []string{"One", "Two", "Three", "Four"})
	wrap(1, 2, 3, 4, 5)
}
func printAll(ns ...any) {
	for i, n := range ns {
		fmt.Printf("%d, %v, %T\n", i, n, n)
	}
}
func wrap(nums ...int) {
	fmt.Println(nums)
	res := add(nums...)
	fmt.Println(res)
}
func add(nums ...int) int {
	var sum int
	for _, num := range nums {
		sum += num
	}
	return sum
}
func sub(nums ...int) int {
	var sum int
	for _, num := range nums {
		sum -= num
	}
	return sum
}
func explain(nums ...int64) {
	fmt.Printf("Type: %T\n", nums)
	fmt.Printf("Length: %d\n", len(nums))
	fmt.Printf("Cap: %d\n", cap(nums))
	fmt.Printf("Numbers: %v\n", nums)
}
func greeting(g string, names ...string) {
	if len(names) == 0 {
		fmt.Println(g + "!")
		return
	}
	for _, name := range names {
		fmt.Printf("%s %s!\n", g, name)
	}
}
