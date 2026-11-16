package main

import (
	"fmt"
	"math"
)

// Интерфейс - набор сигнатур методов. Особенность GO: интерфейсы объявляются неявно - нет implements, если тип
// имеет нужные методы он автоматически реализует интерфейс (duck typing)
type Speaker interface {
	Speak() string
}
type Shape interface {
	Area() float64
	Perimeter() float64
}
type Read interface {
	Read() string
}
type Write interface {
	Write(data string)
}
type RW interface {
	Read
	Write
}
type File struct {
	Name string
	Data string
}

func (f *File) Read() string {
	return f.Data
}
func (f File) Write(data string) {
	f.Data = data
	fmt.Printf("Written into: %s -- %s\n", f.Name, f.Data)
}

type Showrunner struct {
	Name string
}

type ValidationErr struct {
	Field string
	Val   any // = interface{}
	Msg   string
}

func (v *ValidationErr) Error() string {
	return fmt.Sprintf("Validation Error: %v, %s", v.Val, v.Msg)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationErr{
			Field: "age",
			Val:   age,
			Msg:   "age must be positive!",
		}
	}
	return nil
}
func (s Showrunner) Speak() string {
	return s.Name + ":Good evening Misses and Gentlemen!"
}

type Reporter struct {
	Name string
}

func (r Reporter) Speak() string {
	return r.Name + ":Good morning America, this is morning news!"
}

type Square struct {
	Width, Height float64
}
type Circle struct {
	Radius float64
}

func (s *Square) Area() float64 {
	return s.Width * s.Height
}
func (s *Square) Perimeter() float64 {
	return s.Width + s.Height
}
func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func main() {
	var (
		speaker  Speaker
		anything any
		rw       RW = &File{Name: "config.txt"}
	)

	speaker = Showrunner{
		Name: "John Fallen",
	}
	fmt.Println(speaker.Speak())
	speaker = Reporter{
		Name: "Josh Gallen",
	}
	fmt.Println(speaker.Speak())
	speakers := []Speaker{
		Showrunner{Name: "John Fallen"},
		Reporter{Name: "John Gallen"},
		Showrunner{Name: "Chris Tetcher"},
	}
	for _, speaker := range speakers {
		fmt.Println(speaker.Speak())
	}
	shapes := []Shape{
		&Square{Width: 20, Height: 5},
		&Circle{Radius: 5},
		&Square{Width: 10, Height: 3},
	}
	for _, shape := range shapes {
		printShapes(shape)
	}
	total := totalArea(shapes)
	fmt.Println(total)
	// type assertion
	anything = 42
	fmt.Printf("Value of anything is %v -- Type of anything: %T\n", anything, anything)
	anything = "42"
	fmt.Printf("Value of anything is %v -- Type of anything: %T\n", anything, anything)
	anything = true
	fmt.Printf("Value of anything is %v -- Type of anything: %T\n", anything, anything)
	printAnything(42)
	printAnything("42")
	printAnything(true)
	printAnything(Reporter{"John Fallen"})

	data := rw.Read()
	fmt.Println(data)
	rw.Write("Hello World")

	err := validateAge(-5)
	if err != nil {
		fmt.Println(err)
	}
	if validErr, ok := err.(*ValidationErr); ok {
		fmt.Println(validErr.Field)
		fmt.Println(validErr.Val)
	}
	// nil в интерфейсах
	var newSpeaker Speaker = nil
	fmt.Println(newSpeaker == nil)
	var reporter *Reporter = nil
	newSpeaker = reporter
	fmt.Println(newSpeaker == nil)
}

// Полиморфизм (функция принимающая интерфейс работает с any типом который этот тип реализует)
func printShapes(shapes Shape) {
	fmt.Printf("Area: %2.f -- Perimeter: %2.f\n", shapes.Area(), shapes.Perimeter())
}
func totalArea(shapes []Shape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}
func printAnything(v any) {
	fmt.Printf("Value of anything is %v -- Type of anything: %T\n", v, v)
}
