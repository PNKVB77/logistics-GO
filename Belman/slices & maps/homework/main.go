package main

import "fmt"

var prices = map[string]int{"apple": 5, "banana": 4, "cherry": 3}
var ages = map[string]int{"Vit": 21, "Lera": 27, "Kiriill": 22}
var grades = map[string][]int{"Vit": {3, 4}, "Lera": {4, 5}, "Kiriill": {4, 4}}
var words = []string{"apple", "banana", "cherry", "peach", "pear", "watermelon", "melon", "grasp"}
var rusWords = []string{"яблоко", "банан", "вишня", "персик", "груша"}

func main() {
	// 1
	arr := [5]int{10, 20, 30, 40, 50}
	fmt.Println(len(arr))
	arr[2] = 21
	fmt.Println(arr)
	arr2 := arr
	arr2[2] = 22
	fmt.Println(arr2)
	// 2
	var arr3 [3]bool
	var sl []string
	var age = map[string]int{}
	fmt.Println(arr3)
	fmt.Println(sl, sl == nil)
	fmt.Println(age, age == nil)
	// 3
	var s []int
	for i := 0; i < 10; i++ {
		s = append(s, i)
	}
	fmt.Println(s)
	extra := []int{10, 20, 30, 40, 50}
	s = append(s, extra...)
	fmt.Println(s)
	// 4
	letters := []string{"a", "b", "c", "d", "e"}
	fmt.Println(letters[0:3])
	fmt.Println(letters[3:])
	fmt.Println(letters[1:4])
	fmt.Println(letters[1:4])
	// 5
	a := []int{1, 2, 3, 4, 5}
	b := a[1:4]
	b[0] = 99
	fmt.Println(a)
	c := copy(a, b)
	fmt.Println(c)
	// 6
	fmt.Println(countWords([]string{"go", "java", "go", "python", "go", "java"}))
	// 7
	price, found := getPrice("apple")
	if !found {
		fmt.Println("good not found")
	} else {
		fmt.Println(price)
	}
	// 8
	delete(prices, "cherry")
	delete(prices, "peach") // no panic
	fmt.Println(prices)
	var ages = make(map[string]int)
	ages["Vladimir"] = 25
	fmt.Println(ages)
	// 9
	name, found := getAge("Katya")
	if !found {
		fmt.Println("name not found")
	} else {
		fmt.Println(name)
	}
	// 10
	m := map[string]int{"a": 5, "x": 0}
	fmt.Println(getOrDefault(m, "a", -1)) // 5
	fmt.Println(getOrDefault(m, "x", -1)) // 0  (настоящее значение, не -1)
	fmt.Println(getOrDefault(m, "z", -1)) // -1 (ключа нет)
	// 11
	f := []int{1, 2, 3}
	g := []int{4, 3, 2}
	fmt.Println(common(f, g))
	// 12
	fmt.Println(unique([]int{1, 2, 3, 3, 5}))
	// 13
	fmt.Println(invertMap(ages))
	// 14
	for name, m := range grades {
		avg := avgGrade(m)
		fmt.Println(name, avg)
	}
	// 15
	fmt.Println(groupByLen(words))
	fmt.Println(groupByLen(rusWords))

}

func unique(nums []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, num := range nums {
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}
	return result
}

func invertMap(m map[string]int) map[int]string {
	res := make(map[int]string)
	for v, k := range m {
		res[k] = v
	}
	return res
}

func avgGrade(m []int) float64 {
	sum := 0
	for _, v := range m {
		sum += v
	}
	return float64(sum) / float64(len(m))
} // Повторить.

func groupByLen(words []string) map[int][]string {
	res := make(map[int][]string)
	for _, word := range words {
		res[len(word)] = append(res[len(word)], word)
	}
	return res
} // Повторить.

func countWords(words []string) map[string]int {
	res := map[string]int{}
	for _, word := range words {
		res[word]++
	}
	return res
}

func getPrice(name string) (int, bool) {
	value, ok := prices[name]
	if !ok {
		return 0, false
	}
	return value, true
}

func getAge(name string) (int, bool) {
	value, ok := ages[name]
	if !ok {
		return 0, false
	}
	return value, true
}
func getOrDefault(m map[string]int, key string, def int) int {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}

func common(a, b []int) []int {
	set := make(map[int]bool)
	for _, v := range a {
		set[v] = true
	}
	var result []int
	for _, v := range b {
		if set[v] {
			result = append(result, v)
		}
	}
	return result
} // Повторить.
