package main

import "fmt"

// Arrays - fixed size
var nums = [5]int{}

// Slices - dynamic structure
var numbs = []int{1, 2, 3}

// Maps - hash-table (k-v)
var ages = map[string]int{}

// Nil with arrays, slices, maps
// arrays - 0
// slices - nil -> we can add with append
// map - nil -> we cannot add in nil map, but we can init with make
var zeroArray = [3]int{}
var zeroSlice = []int{}
var zeroMap = map[string]string{}

func main() {
	fmt.Println(nums)
	colours := [3]string{"red", "green", "blue"}
	fmt.Println(colours)
	fmt.Println(colours[0])
	fmt.Println(colours[1])
	fmt.Println(colours[2])
	colours[2] = "pink"
	fmt.Println(colours[2])
	fmt.Println(len(colours))
	//
	fmt.Println(numbs)
	emptySlice := []int{}
	fmt.Println(emptySlice)
	slice := make([]int, 5)
	fmt.Println(slice)
	// append
	nums := []int{1, 2, 3}
	fmt.Println(nums)
	extra := []int{4, 5, 6}
	nums = append(nums, extra...)
	fmt.Println(nums)
	// clean slice pattern
	var names []string
	names = append(names, "John")
	names = append(names, "Paul")
	names = append(names, "Ringo")
	fmt.Println(names)
	// slicing
	fruits := []string{"apple", "peach", "pear"}
	fmt.Println(fruits[1:2]) //  peach -> apple and pear don't count
	fmt.Println(fruits[:2])  //  apple, peach -> pear doesn't count
	fmt.Println(fruits[1:])  // peach, pear -> apple doesn't count
	//
	fmt.Println(ages)
	ages["Vitaliy"] = 21
	ages["Kirill"] = 22
	ages["Lera"] = 27
	fmt.Println(ages)
	fmt.Println(len(ages))
	// value, ok
	capitals := make(map[string]string)
	capitals["Ukraine"] = "Kyiv"
	capitals["USA"] = "Washington D.C."
	//capitals["Latvia"] = "Riga"
	fmt.Println(capitals["Ukraine"])
	fmt.Println(capitals["USA"])
	capital, ok := capitals["Latvia"]
	fmt.Println(capital, ok)
	// clean map pattern
	value, ok2 := capitals["Latvia"]
	if !ok2 {
		fmt.Println(value)
	}
	// delete()
	fmt.Println(capitals)
	delete(capitals, "USA")
	fmt.Println(capitals)
	//
	fmt.Println(zeroArray, zeroSlice, zeroMap)
	extraSlice := []int{1, 2, 3}
	zeroSlice = append(zeroSlice, extraSlice...)
	fmt.Println(zeroSlice)
	zeroMap = make(map[string]string)
	zeroMap["England"] = "London"
	fmt.Println(zeroMap)

}
