package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
)

var ErrNegative = errors.New("negative number")
var ErrNotFound = errors.New("not found")

type HttpError struct {
	Code    int
	Message string
}
type ValidationErr struct {
	Field string
	Msg   string
	Err   error
}

func (e *ValidationErr) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("validation failed on %q: %s: %v", e.Field, e.Msg, e.Err)
	}
	return fmt.Sprintf("validation failed on %q: %s", e.Field, e.Msg)
}

func (e *ValidationErr) Unwrap() error {
	return e.Err
}
func main() {
	//1
	//number := -24.5
	//res, err := sqrt(number)
	//if errors.Is(err, ErrNegative) {
	//	fmt.Println(number, "is negative")
	//
	//} else if err != nil {
	//	fmt.Println(number, "is invalid", err)
	//
	//}
	//fmt.Println(res)
	////2
	//str, err := readNumber("number.txt")
	//switch {
	//case errors.Is(err, os.ErrNotExist):
	//	fmt.Println("file does not exist")
	//case errors.Is(err, strconv.ErrSyntax):
	//	fmt.Println("file contains invalid syntax")
	//case err != nil:
	//	fmt.Println("unknown error", err)
	//default:
	//	fmt.Println(str, "is valid")
	//}
	////3
	//for _, code := range []int{201, 404, 500, 418} {
	//	var c *HttpError
	//	err := fetch(code)
	//	switch {
	//	case err == nil:
	//		fmt.Println(code, "is ok")
	//	case errors.As(err, &c):
	//		switch c.Code {
	//		case 201:
	//			fmt.Println(code, "is ok")
	//		case 404:
	//			fmt.Printf("%d: not found\n", code)
	//		case 500:
	//			fmt.Printf("%d: internal server error\n", code)
	//		default:
	//			fmt.Printf("%d: unknown http error\n", code)
	//		}
	//	default:
	//		fmt.Println("other err", err)
	//	}
	//}
	//4
	//err := error(&ValidationErr{
	//	Field: "id",
	//	Msg:   "user lookup failed",
	//	Err:   ErrNotFound,
	//})
	//fmt.Println(errors.Is(err, ErrNotFound)) // true
	//var ve *ValidationErr
	//if errors.As(err, &ve) {
	//	fmt.Println("As:", ve.Field, ve.Msg) // As: id user lookup failed
	//}
	//5
	user := []struct {
		name string
		age  int
	}{
		{"Anna", 21},
		{"", 22},
		{"Anna", -5},
		{"Vit", 120},
	}
	for _, v := range user {
		err := validateUser(v.name, v.age)
		var ve *ValidationErr
		switch {
		case err == nil:
			fmt.Println("Validation succeeded", v.name, v.age)
		case errors.As(err, &ve):
			fmt.Printf("%q %d -> field %s: %s\n", v.name, v.age, ve.Field, ve.Msg)
		default:
			fmt.Println("unexpected error:", err)
		}
	}
}
func readNumber(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("cannot open file: %s -> %w", path, err)
	}
	defer f.Close()
	n, err := strconv.Atoi(path)
	if err != nil {
		return 0, fmt.Errorf("cannot parse number: %s -> %w", path, err)
	}
	return n, nil
}

//	func fetch(code int) error {
//		if code >= 400 {
//			return &HttpError{Code: code, Message: http.StatusText(code)}
//		}
//		return &HttpError{Code: code, Message: http.StatusText(code)}
//	}
func sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, fmt.Errorf("sqrt(%v): %w", x, ErrNegative)
	}
	return math.Sqrt(x), nil
}
func validateUser(name string, age int) error {
	if name == "" {
		return &ValidationErr{Field: "name", Msg: "name is empty"}
	} else if age < 0 || age >= 120 {
		return &ValidationErr{Field: "age", Msg: "age is out of range"}
	}
	return nil
}
