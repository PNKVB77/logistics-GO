package main

import "fmt"

func main() {
	////1
	//for i := 10; i > 0; i-- {
	//	fmt.Println(i)
	//}
	//i := 10
	//for i > 0 {
	//	fmt.Println(i)
	//	i--
	//}
	//v := 10
	//for {
	//	fmt.Println(v)
	//	v--
	//	if v > 5 {
	//		break
	//	}
	//
	//}
	//2
	//for i := 1; i < 20; i++ {
	//	if i%3 == 0 {
	//		continue
	//	}
	//	fmt.Println(i)
	//}
	//3
	nums := []int{4, 8, 15, 16, 23, 42}
	fmt.Println(sum(nums...))
	fmt.Println(max(nums...))
	//4
	str := "Привет GO!"
	for _, c := range str {
		fmt.Println(len(str), rune(c))
	}
	for i, c := range str {
		fmt.Printf("Index: %d, Value: %c, Code: %d\n", i, c, c)
	}
	// GO хранить строки как последовательность байтов, а не символов
	for i := 0; i < len(str); i++ {
		fmt.Printf("Index:%d\n", str[i])
	}
	//5
	numbs := []int{4, 8, 15, 16, 23, 42}
	for i, j := 0, len(numbs)-1; i < j; i, j = i+1, j-1 {
		fmt.Println(numbs[i], numbs[j])
	}
	string := "Hello World!"
	//fmt.Println(reverseStr(string))
	//reverseSlice(numbs)
	//fmt.Println(numbs)
	//6
	countWords(string)

}
func sum(nums ...int) int {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}
func max(nums ...int) int {
	max := nums[0]
	for _, num := range nums {
		if num > max {
			max = num
		}
	}
	return max
}
func reverseStr(str string) string {
	r := []rune(str)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
func reverseSlice(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
func countWords(str string) {
	res := map[string]int{}
	var order []string //начни с первого
	for _, word := range str {
		if res[string(word)] == 0 { //встретились первыми
			order = append(order, string(word))
		}
		res[string(word)]++
	}
	for _, word := range order {
		fmt.Printf("%s: %d\n", word, res[word])
	}
}
