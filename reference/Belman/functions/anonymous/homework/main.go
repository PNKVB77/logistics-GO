package main

import (
	"fmt"
	"sort"
)

func main() {
	//1
	res := func(a, b float64) float64 {
		return a + b/2
	}(65, 35)
	fmt.Println(res)
	//2
	op := func(a, b int) int {
		return a + b
	}
	fmt.Println(op(10, 3))
	op = func(a, b int) int {
		return a - b
	}
	fmt.Println(op(10, 3))
	op = func(a, b int) int {
		return a * b
	}
	fmt.Println(op(10, 3))
	//3
	makeCounter := func() func() int {
		counter := 0
		return func() int {
			counter++
			return counter
		}

	}
	cnt1 := makeCounter()
	cnt2 := makeCounter()
	fmt.Println(cnt1(), cnt2())
	fmt.Println(cnt1())
	fmt.Println(cnt2())
	fmt.Println(cnt1())
	fmt.Println(cnt2())
	//counter := 0
	//increment := func() int {
	//	counter++
	//	return counter
	//}
	//fmt.Println(increment())
	//fmt.Println(increment())
	//4
	acc := makeAccumulator()
	fmt.Println(acc(10))
	fmt.Println(acc(5))
	fmt.Println(acc(6))
	ac2 := makeAccumulator()
	fmt.Println(ac2(20))
	fmt.Println(ac2(5))
	fmt.Println(ac2(6))
	fmt.Println(acc(7))
	//5
	multiplier := func(factor int) func(int) int {
		return func(int) int {
			return factor * factor
		}
	}
	double := multiplier(3)
	triple := multiplier(3)
	fmt.Println(double(3))
	fmt.Println(triple(3))
	//6
	result := func() string {
		temp := "Temp string"
		return temp
	}
	fmt.Println(result())
	//fmt.Println(temp)
	//7
	n := []int{1, 2, 3, 4, 5}
	fmt.Println(filter(n, isEven))
	squares := mapInts(n, func(i int) int { return i * i })
	fmt.Println(squares)
	//8
	sl := []string{"java", "python", "go", "javascript", "rust", "C"}
	sort.Slice(sl, func(i, j int) bool { return len(sl[i]) < len(sl[j]) })
	fmt.Println(sl)
	sort.Slice(sl, func(i, j int) bool {
		if len(sl[i]) != len(sl[j]) {
			return len(sl[i]) > len(sl[j])
		}
		return sl[i] < sl[j]
	})
	fmt.Println(sl)
	//9

}
func makeAccumulator() func(int) int {
	acc := 0
	return func(n int) int {
		acc += n
		return acc
	}
}
func filter(nums []int, pred func(int) bool) []int {
	sort.Slice(nums, func(i, j int) bool {
		predNum := nums[i] + nums[j]
		return pred(predNum)
	})
	return nums
}
func mapInts(nums []int, f func(int) int) []int {
	result := make([]int, 0, len(nums))
	for _, n := range nums {
		result = append(result, f(n))
	}
	return result
}
func isEven(n int) bool {
	return n > 0 && n%2 == 1
}
