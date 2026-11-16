package main

import (
	"fmt"
	"slices"
)

func main() {
	/*
		-- указатель на базовый массив (область в памяти)
		-- len (длина)
		-- cap (емкость)
	*/
	x := make([]int, 5)
	fmt.Printf("Slice: %v -- Length: %v -- Capacity: %v, Address: %v\n", x, len(x), cap(x), &x[4])
	y := make([]int, 5, 10)
	fmt.Println(y, len(y), cap(y))
	x = append(x, 3, 5, 7)
	fmt.Printf("Slice: %v -- Length: %v -- Capacity: %v, Address: %v\n", x, len(x), cap(x), &x[3])
	y = append(y, 4, 5, 6, 7)
	fmt.Println(y, len(y), cap(y))

	z := [5]int{1, 2, 3, 4, 5}
	d := z[1:3] // 2 3
	d[1] = 777
	fmt.Println(d) // 2 - 0 777 - 1
	fmt.Println(z)
	fmt.Println(z, len(z), cap(z))
	fmt.Println(d, len(d), cap(d))
	d = append(d, 7)
	fmt.Println(d, len(d), cap(d))

	src := make([]int, 5)
	dst := make([]int, len(src))
	copied := copy(dst, src)
	fmt.Println(copied)
	fmt.Println(src)
	fmt.Println(dst)
	dst[0] = 100
	fmt.Println(dst) // 100 0 0 0 0
	fmt.Println(src) // 0 0 0 0 0

	var nilSlice []int
	emptySlice := []int{}
	makeSlc := make([]int, 0)
	fmt.Println(nilSlice == nil, nilSlice)
	fmt.Println(emptySlice == nil, emptySlice)
	fmt.Println(makeSlc == nil, makeSlc)
	ap := append(makeSlc, 4, 5, 6, 7)
	fmt.Println(ap, makeSlc == nil)

	items := []int{1, 2, 3, 4, 5}
	fmt.Println(items)
	items = slices.Delete(items, 2, 4)
	fmt.Println(items)
	/*
		Under the hood: copy(s[i:], s[j:]) -> clear(s[newLen:]) -> s = s[:newLen]
	*/
	data := []int{10, 20, 30, 40, 50}
	modifySlice(data)
	fmt.Println(data)
	tryToChange(data)
	fmt.Println(data)
}
func modifySlice(s []int) {
	if len(s) > 0 {
		s[0] = 777
	}
}
func tryToChange(s []int) {
	s = append(s, 4) // new base array
	fmt.Println(s)
}
