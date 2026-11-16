package main

import (
	"fmt"
	"math"
)

//
//var ErrNotFound = errors.New("not found")
//
//type Speaker interface {
//	Speak() string
//}
//type Stringer interface {
//	String() string
//}
//type Shape interface {
//	Area() float64
//	Perimeter() float64
//}
//type Closer interface {
//	Close() error
//}
//type Read interface {
//	Read() string
//}
//type Write interface {
//	Write(data string)
//}
//type ReadWriteCloser interface {
//	RW
//	Closer
//}
//type RW interface {
//	Read
//	Write
//}
//type File struct {
//	Name string
//	Data string
//}
//
//func (f *File) Close() error {
//	return nil
//}
//func (f *File) Read() string {
//	return fmt.Sprintf("%s %s", f.Name, f.Data)
//}
//func (f *File) Write(data string) {
//	f.Data = data
//	fmt.Printf("Written into: %s -- %s\n", f.Name, f.Data)
//}
//
//type Showrunner struct {
//	Name string
//}
//
//func (s Showrunner) Speak() string {
//	return s.Name + ":Good evening Misses and Gentlemen!"
//}
//func (s Showrunner) String() string {
//	return s.Name + ":Good evening Misses and Gentlemen!"
//}
//
//type Reporter struct {
//	Name string
//}
//
//func (r Reporter) Speak() string {
//	return r.Name + ":Good morning America, this is morning news!"
//}
//func (r Reporter) String() string {
//	return r.Name + ":Good morning America, this is morning news!"
//}
//
//type Anchor struct {
//	Name string
//}
//
//func (a Anchor) Speak() string {
//	return a.Name + ":Good afternoon Misses and Gentlemen!"
//}
//
//type Square struct {
//	Width, Height float64
//}
//type Circle struct {
//	Radius float64
//}
//type Triangle struct {
//	Width, Height float64
//}
//type Rectangle struct {
//	Width, Height float64
//}
//
//func (s *Square) Area() float64 {
//	return s.Width * s.Height
//}
//func (s *Square) Perimeter() float64 {
//	return s.Width + s.Height
//}
//func (c *Circle) Area() float64 {
//	return math.Pi * c.Radius * c.Radius
//}
//func (c *Circle) Perimeter() float64 {
//	return 2 * math.Pi * c.Radius
//}
//func (t *Triangle) Perimeter() float64 {
//	return t.Width + t.Height
//}
//func (t *Triangle) Area() float64 {
//	return t.Width*t.Width + t.Height*t.Height
//}
//func (re *Rectangle) Area() float64 {
//	return re.Width * re.Height
//}
//func (re *Rectangle) Perimeter() float64 {
//	return re.Width * re.Height
//}
//
//type ValidationErr struct {
//	Field string
//	Val   any // = interface{}
//	Msg   string
//}
//
//func (v *ValidationErr) Error() string {
//	return fmt.Sprintf("Validation Error: %v, %s", v.Val, v.Msg)
//}
//
//type Notifier interface {
//	Send(to, msg string) error
//}
//type EmailNotifier struct {
//	to      string
//	from    string
//	subject string
//}
//
//func (e *EmailNotifier) Send(to, msg string) error {
//	if to == "" {
//		return &ValidationErr{Field: "to", Val: to, Msg: "empty address"}
//	}
//	fmt.Printf("[email from:%s to %s] %s\n", e.from, to, msg)
//
//	return nil
//}
//
//type SMSNotifier struct {
//	to      string
//	from    string
//	message string
//}
//
//func (s *SMSNotifier) Send(to, msg string) error {
//	if to == "" {
//		return &ValidationErr{Field: "to", Val: to, Msg: "empty address"}
//	}
//	fmt.Printf("[SMS from:%s to %s] %s\n", s.from, to, msg)
//
//	return nil
//}
//
//type ConsoleNotifier struct {
//	to      string
//	from    string
//	message string
//}
//
//func (c *ConsoleNotifier) Send(to, msg string) error {
//	if to == "" {
//		return &ValidationErr{Field: "to", Val: to, Msg: "empty address"}
//	}
//	fmt.Printf("[console message from:%s to %s] %s\n", c.from, to, msg)
//
//	return nil
//}
//func notifyAll(notifiers []Notifier, to, msg string) []error {
//	var errs []error
//	for _, n := range notifiers {
//		err := n.Send(to, msg)
//		if err != nil {
//			return append(errs, err)
//		}
//	}
//	return nil
//}
//func main() {
//	speakers := []Speaker{
//		&Showrunner{
//			Name: "Showrunner",
//		},
//		Reporter{
//			Name: "Reporter",
//		},
//		Anchor{
//			Name: "Anchor",
//		},
//		Showrunner{
//			Name: "Showrunner",
//		},
//	}
//	for _, speaker := range speakers {
//		fmt.Println(speaker)
//	}
//	strs := []Stringer{
//		Reporter{
//			Name: "Reporter",
//		},
//		Showrunner{
//			Name: "Showrunner",
//		},
//	}
//	for _, str := range strs {
//		fmt.Println(str.String())
//	}
//	shapes := []Shape{
//		&Square{Width: 20, Height: 5},
//		&Circle{Radius: 5},
//		&Square{Width: 10, Height: 3},
//		&Triangle{Width: 25, Height: 5},
//		&Rectangle{Width: 25, Height: 5},
//	}
//	for _, shape := range shapes {
//		printShapes(shape)
//	}
//	total := totalArea(shapes)
//	fmt.Printf("Total Area: %.2f\n", total)
//
//	printAnything(4)
//	printAnything("42")
//	printAnything(42.5)
//	printAnything([]int{1, 2, 3})
//
//	//anything := 42
//	//s, ok := anything.(string)
//	//if !ok {
//	//	fmt.Println("anything is not a string")
//	//} else {
//	//	fmt.Println(s)
//	//}
//	for _, shape := range shapes {
//		fmt.Println(describe(shape))
//	}
//	var rwc ReadWriteCloser = &File{Name: "test.txt", Data: "Hello World!"}
//	fmt.Println(rwc.Read())
//	a := &File{Name: "test.txt", Data: "Hello World!"}
//	b := &File{Name: "test.txt"}
//	copyData(a, b)
//	fmt.Println(a.Data)
//
//	name := ""
//	err := validateName(name)
//	if err != nil {
//		fmt.Errorf("register user: %w", err)
//	}
//	var ve *ValidationErr
//	if errors.As(err, &ve) {
//		fmt.Println(ve.Field)
//	}
//	fmt.Println(err)
//	c := &File{}
//	d := &File{Name: "test.txt"}
//
//	err = copyData(c, d)
//	if err != nil {
//		err = fmt.Errorf("failed to copy data: %w", err) // сохраняем обёртку
//	}
//	if errors.Is(err, ErrNotFound) {
//		fmt.Println("not found")
//	}
//	fmt.Println(err)
//
//	if find(5) != nil {
//		fmt.Println("ошибка!")
//	}
//
//	tests := []Notifier{
//		&EmailNotifier{from: "Secretary", subject: "Meeting at 12 pm"},
//		&SMSNotifier{from: "phone company", message: "renew your subscription!"},
//		&ConsoleNotifier{from: "your-fav game", message: "don't miss your daily activity!"},
//	}
//
//	errs := notifyAll(tests, "receiver", "Hello World!")
//	for _, err := range errs {
//		if err != nil {
//			fmt.Errorf("failed to notify all tests: %w", err)
//		}
//		var validErr *ValidationErr
//		if errors.As(err, &validErr) {
//			fmt.Println(validErr.Field, validErr.Msg)
//		}
//	}
//}
//func printShapes(shapes Shape) {
//	fmt.Printf("Area: %2.f -- Perimeter: %2.f\n", shapes.Area(), shapes.Perimeter())
//}
//func totalArea(shapes []Shape) float64 {
//	var total float64
//	for _, shape := range shapes {
//		total += shape.Area()
//	}
//	return total
//}
//func printAnything(v any) {
//	switch v.(type) {
//	case int:
//		fmt.Println("int")
//	case float64:
//		fmt.Println("float64")
//	case string:
//		fmt.Println("string")
//	default:
//		fmt.Println("unknown")
//	}
//}
//func describe(s Shape) string {
//	switch s.(type) {
//	case *Square:
//		return "Square"
//	case *Circle:
//		return "Circle"
//	case *Triangle:
//		return "Triangle"
//	default:
//		return "unknown"
//	}
//}
//func copyData(src Read, dst Write) error {
//	if src == nil || dst == nil {
//		return errors.New("nil src or dst")
//	}
//	data := src.Read()
//	if data == "" {
//		return ErrNotFound
//	}
//	dst.Write(data)
//	return nil
//}
//func validateName(name string) error {
//	if name == "" || len(name) > 255 || len(name) == 1 {
//		return &ValidationErr{Field: "name", Val: name, Msg: "invalid name"}
//	}
//	return nil
//}
//func find(id int) error {
//	if id < 0 {
//		return &ValidationErr{Field: "id", Val: id, Msg: "bad id"}
//	}
//	return nil
//}

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Stringer interface {
	String() string
}
type Incrementer interface {
	Inc()
}
type Counter struct {
	Value int
}

func (c *Counter) Inc() {
	c.Value++
}

type ValidationErr struct {
	Field   string
	Message string
}

func (e *ValidationErr) Error() string {
	return fmt.Sprintf("%s %s", e.Field, e.Message)
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r *Rectangle) Area() float64 {
	return r.Height * r.Width
}
func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Triangle struct {
	X, Y, Z float64
}

func (t *Triangle) Area() float64 {
	return math.Pi * t.Y * t.Z
}
func (t *Triangle) Perimeter() float64 {
	return 2 * math.Pi * t.Y
}

type Money struct {
	Amount   int
	Currency string
}

func (m *Money) String() string {
	rub := m.Amount / 100
	kop := m.Amount % 100
	return fmt.Sprintf("%d.%02d: %s", rub, kop, m.Currency)
}
func totalArea(shapes []Shape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}
func validateAge(age int) error {
	if age < 0 || age > 150 {
		return &ValidationErr{
			Field:   "age",
			Message: "age must be between 0 and 150.",
		}
	}
	return nil
}
func describe(v any) {
	switch v.(type) {
	case int:
		fmt.Println("int", v)
	case string:
		fmt.Println("string", v)
	case bool:
		fmt.Println("bool", v)
	case []int:
		fmt.Println("[]int", v)
	case error:
		fmt.Println("error", v)
	case fmt.Stringer:
		fmt.Println("stringer", v)
	default:
		fmt.Println("unknown type", v)
	}
}
func main() {
	shapes := []Shape{
		&Rectangle{3, 4},
		&Rectangle{5, 6},
		&Circle{10},
		&Triangle{3, 4, 5},
	}
	fmt.Printf("Area: %.2f\n", totalArea(shapes))
	fmt.Println(&Money{
		Amount:   12550,
		Currency: "USD",
	})
	fmt.Println(validateAge(-5))
	fmt.Println(validateAge(5))
	val := &Counter{Value: 45}
	val.Inc()
	fmt.Println(val)
	describe(43)
	describe("string")
	describe(false)
	describe([]int{1, 2, 3})
	describe(56.7)
}
