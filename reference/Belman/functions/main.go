package main

import "fmt"

func main() {

	greetings()
	sayMyName("Vitalik")
	res := multiply(7, 10)
	fmt.Println(res)

	num := 10
	fmt.Println(num)
	tryToModify(num)
	fmt.Println(num)

	x, y := divide(18, 4)
	fmt.Println(x, y)

	// first class functions
	var operation func(int, int) int
	operation = multiply
	fmt.Println(operation(6, 9))
	operation = add
	fmt.Println(operation(6, 9))
	// functions as argument
	numbs := []int{1, 2, 3, 4, 5}
	fmt.Println(numbs)
	doubled := applyToAll(numbs, double)
	fmt.Println(doubled)

}

func double(x int) int {
	return x * 2
}
func applyToAll(nums []int, function func(int) int) []int {
	res := make([]int, len(nums))
	for i, num := range nums {
		res[i] = function(num)
	}
	return res
}

func tryToModify(n int) {
	n = 777
	fmt.Println("Copy:", n)
}
func greetings() {
	fmt.Println("Hello World")
}

func sayMyName(name string) {
	fmt.Println("Name:", name)
}
func multiply(x, y int) int {
	return x * y
}
func add(a, b int) int {
	return a + b
}

func divide(c, d int) (int, int) {
	return c / d, c % d
}
