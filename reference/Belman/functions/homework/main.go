package main

import (
	"errors"
	"fmt"
)

var ErrDivideByZero = errors.New("you cannot divide by zero")

func main() {
	// 1
	squared := square(11)
	fmt.Println(squared)
	summed := sum(45, 73, 92)
	fmt.Println(summed)
	// 2
	fmt.Println(minMax(27, 13))
	// 3
	x, y, err := divide(26, 4)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(x, y)
	// 4
	n := 59
	increment(n)
	fmt.Println(n)
	incrementPtr(&n)
	fmt.Println(n)
	// 5
	var operation func(int, int) int
	operation = add
	fmt.Println(operation(56, 67))
	operation = subtract
	fmt.Println(operation(67, 43))
	operation = multiply
	fmt.Println(operation(67, 67))
	fmt.Println(calculate(4, 4, add))
	fmt.Println(calculate(4, 4, subtract))
	fmt.Println(calculate(4, 4, multiply))
	// 6
	nums := []int{2, 4, 6}
	fmt.Println(filter(nums, isEven))
	// 7
	fmt.Println(reduce(nums, add, 1))
	fmt.Println(filter(nums, func(x int) bool { return x%2 == 0 }))
	fmt.Println(reduce(nums, func(x, y int) int { return x + y }, 3))
	// 6.1
	fmt.Println(counts(nums, isOdd))
	fmt.Println(counts(nums, isEven))
	// 6.2
	fmt.Println(all(nums, isOdd))
	fmt.Println(any(nums, isOdd))
}

func square(x int) int {
	return x * x
}

func sum(a, b, c int) int {
	return a + b + c
}

func minMax(a, b int) (int, int) {
	return a - b, a + b
}

func divide(c, d int) (int, int, error) {
	if d == 0 {
		return c, d, ErrDivideByZero
	}
	return c / d, c % d, nil
}

func increment(n int) {
}

func incrementPtr(n *int) {
}

func add(a, b int) int {
	return a + b
}
func multiply(a, b int) int {
	return a * b
}

func subtract(a, b int) int {
	return a - b
}

func calculate(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

func filter(nums []int, pred func(int) bool) []int {
	var res []int
	for _, num := range nums {
		if pred(num) {
			res = append(res, num)
		}
	}
	return res
}

func isEven(x int) bool {
	return x%2 == 0
}

func isOdd(x int) bool {
	return x&(x-1) == 0
}

func reduce(nums []int, f func(int, int) int, init int) int {
	acc := init
	for _, num := range nums {
		acc = f(acc, num)
	}
	return acc
} // Повторить.

func counts(nums []int, pred func(int) bool) int {
	var n = 0
	for _, num := range nums {
		if pred(num) {
			n++
		}
	}
	return n
} // Повторить.

func all(nums []int, pred func(int) bool) bool {
	for _, num := range nums {
		if !pred(num) {
			return false
		}
	}
	return true
} // Повторить.

func any(nums []int, pred func(int) bool) bool {
	for _, num := range nums {
		if pred(num) {
			return true
		}
	}
	return false
} // Повторить.
