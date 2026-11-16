package main

import "fmt"

var age int
var height float64
var name string
var myRune rune
var hasJob bool

// int8 - -128 -> 127 - 1 byte
// int16 - -32768 -> 32767 - 2 bytes
// int32 - +/- 2 mlr - 4 bytes
// int64 - +/- 9 qi - 8 bytes

// uint8 (byte) -> 0-255
// uint16 -> 0-65535
// uint32 -> 0-4 mlr
// uint64 -> 0-18 qi

// float32 -> 7 chs
// float64 -> 15 chs (default)
func main() {
	var myUint8 uint8 = 255
	var myInt8 int8 = -128
	fmt.Println(myInt8)
	var MyUintByte byte = 255

	fmt.Printf("Zero Value: %d -> %v, %v, %v\n", age, myUint8, myInt8, MyUintByte)
	var myFloat64 = 1.23456
	var myFloat32 float32 = 1.234565667

	fmt.Printf("Zero Value: %.1f -> %v, %.9f\n", height, myFloat64, myFloat32)

	var myString string = "hello world"
	fmt.Printf("Zero Value: %s -> %v\n", name, myString)

	multistr := `this is 
a 
multistree type`

	fmt.Println(multistr)

	//engRune := 'A'
	rusRune := 'Б'

	fmt.Printf("Symbol: %c -> Code: %d, %T\n", rusRune, rusRune, rusRune)

	isMarried := false
	isYoung := true

	fmt.Printf("Zero Value: %v -> %v, %v\n", hasJob, isMarried, isYoung)

	c := 7
	d := 9.5
	// result := c + d -> strong type
	result := float64(c) + d

	fmt.Println(result)

	strString := string(77)
	fmt.Printf("Value of strString:%s \n", strString)
	fmt.Sprintf("Value of strString:%s \n", strString)

	num := 7
	str := "P7nkman"
	fmt.Printf("Value: %v -> Type: %T \n", num, num)
	fmt.Printf("Value: %v -> Type: %T \n", str, str)

	a, b, e := 1, 2, 3
	a, b, e = e, a, b
	fmt.Println(a, b, e)

}
