package main

import (
	"fmt"
	"slices"
)

func main() {
	//1
	s := make([]int, 3, 6)
	fmt.Println(len(s), cap(s), &s[0])
	s = append(s, 1, 2, 3, 4)
	fmt.Println(len(s), cap(s), &s[0])
	//2
	z := [5]int{1, 2, 3, 4, 5}
	d := z[1:4]
	fmt.Println(len(d), cap(d))
	d[0] = 100
	fmt.Println(z)
	//3
	d = append(d, 50)
	fmt.Println(z)
	d = append(d, 75)
	fmt.Println(z, cap(z))
	//4
	var emptySlice []int
	for {
		fmt.Println("empty slice cap", emptySlice, cap(emptySlice))
		emptySlice = append(emptySlice, 7)
		if len(emptySlice) == 20 {
			break
		}
	}
	//5
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)
	copy(dst, src)
	fmt.Println(dst)
	//6
	var s1 []int
	sl := []int{}
	nilSl := make([]int, 0)
	fmt.Println(s == nil, sl == nil, nilSl == nil, s1, sl, nilSl)
	nilSl = append(nilSl, 5)
	fmt.Println(nilSl)
	//7
	nums := []int{1, 2, 3, 4, 5}
	nums = slices.Delete(nums, 1, 3)
	fmt.Println(nums)
	for i := 0; i < len(nums); i++ {
		nums = append(nums[:i], nums[i+1:]...)
		fmt.Println(nums)
	}
	//8
	s2 := make([]int, 3)
	setFirst(s2)
	fmt.Println(s2, cap(s2), &s2[0])
	addOne(&s2)
	fmt.Println(s2, cap(s2), &s2[0])
	//9
	a := []int{10, 20, 30, 40, 50}
	b := a[1:3]
	b = append(b, 999)
	fmt.Println(a, cap(a), &a[0], "\n", b, cap(b), &b[0])
}
func setFirst(s []int) {
	s[0] = 999
}
func addOne(s *[]int) {
	*s = append(*s, 999)
}
