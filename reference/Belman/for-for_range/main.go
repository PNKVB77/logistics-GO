package main

import "fmt"

func main() {
	count := 0
	for count < 5 {
		fmt.Println(count)
		count++
	}

	counter := 0
	for {
		fmt.Println(counter)
		counter++
		if counter == 5 {
			break
		}
	}
	for i := 0; i < 5; i++ {
		if i == 3 {
			continue
		}
		fmt.Println(i)
	}
	nums := []int{1, 2, 3, 4, 5}
	for _, num := range nums {
		fmt.Println(num)
	}
	// range with string
	str := "hello"
	rusStr := "привет"
	for i, char := range str {
		fmt.Printf("Inx: %d -- Symbol: %c -- Code: %d\n", i, char, char)
	}
	for i, char := range rusStr {
		fmt.Printf("Inx: %d -- Symbol: %c -- Code: %d\n", i, char, char)
	}
	slc := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(slc)-1; i < j; i, j = i+1, j-1 {
		fmt.Println(slc[i], slc[j])
	}
}
