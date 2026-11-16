package main

import (
	"fmt"
	"sort"
	"time"
)

func main() {
	func() {
		fmt.Println("Hello World")
	}()

	func(name string) {
		fmt.Println("Hello", name)
	}("Worlds!")

	res := func(a, i int) int {
		return a * i
	}(2, 4)
	fmt.Println(res)

	greetings := func(name string) {
		fmt.Printf("Здравствуйте, %s!\n", name)
	}
	greetings("Kirill")
	greetings("Maria")

	greetings = func(name string) {
		fmt.Printf("Hello, %s!\n", name)
	}
	greetings("Josh")
	//Closure
	counter := 0
	increment := func() {
		counter++
		fmt.Print(counter, "\n")
	}
	increment()
	increment()
	increment()

	makeCounter := func() func() int {
		counter := 0 // Lives in Closure
		return func() int {
			counter++
			return counter
		}
	}
	c1 := makeCounter()
	c2 := makeCounter() // Independent count
	fmt.Println(c1())
	fmt.Println(c2())
	fmt.Println(c1())
	fmt.Println(c2())
	fmt.Println(c1())
	fmt.Println(c2())
	//Callback
	nums := []int{1, 6, 3, 9, 5}
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] > nums[j]
	})
	// Why is this callback? Мы передаем функцию sort, но не вызоваем ее - вызовает ее sort "внутри себя"
	//а мы только передаем логику поведения

	//IIFE
	result := func() string {
		temp := "Temp variadic"
		return temp
	}
	fmt.Println(result()) // !temp
	//Closure measure time (like goroutines)
	measureTime := func(name string, f func()) {
		start := time.Now()
		f() // long-sleep func
		elapsed := time.Since(start)
		fmt.Printf("%s took %s\n", name, elapsed)
	}
	measureTime("Too long", func() {
		time.Sleep(1 * time.Second)
	})
	multiplier := func(factor int) func(int) int {
		return func(int) int {
			return factor * factor
		}
	}
	double := multiplier(3)
	triple := multiplier(3)
	fmt.Println(double(3))
	fmt.Println(triple(3))
}
