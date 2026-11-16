package main

import (
	"fmt"
	"strconv"
)

func main() {
	var result int
	var err error
	if true {
		result, err = strconv.Atoi("42")
		_, _ = result, err
	}
	fmt.Println(result, err)
	count := 6

	{
		count := 7
		fmt.Println(count)
	}

	fmt.Println(count)
}
