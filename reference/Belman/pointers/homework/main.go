package main

import "fmt"

func main() {
	//1
	//a := 10
	//p := &a
	//fmt.Println(p)
	//*p *= 2
	//fmt.Println(a)
	//2
	//a := 5
	//b := 3
	//swap(&a, &b)
	//fmt.Println(a, b)
	//3
	//n := 4
	//double(n)
	//fmt.Println(n) // 4
	//doublePtr(&n)
	//fmt.Println(n) // 8
	//4
	//num := new(42)
	//var x int = 42
	//fmt.Println(&x)
	//fmt.Println(*num)
	//5
	//var p *string
	//fmt.Println(p)
	//6
	//n := 5
	//p1, p2 := &n, &n
	//*p1 = n + 1
	//fmt.Println(*p2)
	//fmt.Println(p1 == p2)
	//7
	//var p = new(int)
	//pp := &p
	//**pp = 8
	//fmt.Println(pp)
	//8
	//fmt.Println(newCounter())
	//9
	user := User{
		Name: "Jack",
	}
	fmt.Println(&user)
	rename(&user, "Джек")
	fmt.Println(&user)
}

func rename(u *User, s string) {
	u.Name = s
	fmt.Println(u.Name)
}
func swap(a, b *int) {
	*a, *b = *b, *a
}
func double(n int) {
	n *= 2
}
func doublePtr(n *int) {
	*n *= 2
}
func newCounter() *int {
	n := 5
	return &n
}

type User struct {
	Name string
}
