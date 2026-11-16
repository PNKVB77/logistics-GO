package main

import (
	"fmt"
	"strings"
)

func main() {
	//1
	fmt.Println(maxOf())
	fmt.Println(maxOf(0, 0, 0))
	fmt.Println(maxOf(3, 4))
	fmt.Println(maxOf(3, 7, 45, 81))
	fmt.Println(maxOf(3, 7))
	//2
	fmt.Println(product(2, 4, 6, 5))
	//3
	nums := []int{3, 7, 2}
	fmt.Println(maxOf(nums...))
	fmt.Println(product(nums...))
	//4
	words := []string{"golang", "go", "python", "ruby"}
	fmt.Println(join("", "str", "rts"))
	fmt.Println(join("", words...))

}

func maxOf(nums ...int) (int, bool) {
	sum := 0
	if len(nums) == 0 {
		return sum, false
	}
	for _, num := range nums {
		if num > sum {
			sum = num
		}
	}
	return sum, true
}
func product(nums ...int) int {
	sum := 0
	for i := range nums {
		sum += nums[i]
	}
	return sum
}
func join(sep string, parts ...string) string {
	if len(parts) == 0 {
		return ""
	}
	var str strings.Builder
	str.WriteString(parts[0])
	for _, part := range parts[1:] {
		str.WriteString(sep)
		str.WriteString(part)
	}
	res := str.String()
	return res

}
