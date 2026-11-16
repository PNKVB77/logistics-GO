package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var ErrNegativeAge = errors.New("age is negative")
var ErrDivideByZero = errors.New("divide by zero")
var ErrEmptyConfig = errors.New("empty config")

type ValidationError struct {
	Field string
	Msg   string
}
type ParseError struct {
	Line int
	Err  error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("Parse Error on line: %d: %v", e.Line, e.Err)
}
func (e *ParseError) Unwrap() error {
	return e.Err
}
func (e *ValidationError) Error() string {
	return fmt.Sprintf("field:%s -- msg:%s", e.Field, e.Msg)
}
func main() {
	//1
	for _, str := range []string{"", "abc", "-5", "42"} {
		n, err := parseAge(str)
		switch {
		case err == nil:
			fmt.Println(str, "->", n)
		case errors.Is(err, strconv.ErrSyntax):
			fmt.Println("not a number")
		case errors.Is(err, ErrNegativeAge):
			fmt.Println("negative age")
		case err != nil:
			fmt.Println("unknown error:", err)
		}
	}
	//2
	//v := ValidationError{Field: "f", Msg: "m"}
	p := &ValidationError{Field: "f", Msg: "m"}

	describe(p) // компилируется
	//describe(v) // ошибка компиляции
	//3
	file := "main.go"
	fmt.Println(countLines(file))
	//4
	test := []struct{ a, b int }{
		{10, 2},
		{7, 0},
		{0, 5},
		{9, 3},
	}
	for _, v := range test {
		res, err := safeDivide(v.a, v.b)
		if err != nil {
			fmt.Printf("%d/%d: error %v\n", v.a, v.b, err)
			continue
		}
		fmt.Printf("%d/%d = %v\n", v.a, v.b, res)
	}
	//5
	err := badValidate(5)
	fmt.Println(err != nil)
	fmt.Printf("%T -- %v\n", err, err)
	err = goodValidate(-5)
	fmt.Println(err != nil)
	fmt.Printf("%T -- %v\n", err, err)
	//6
	path := "/nonexistent/dir/out.txt"
	lines := []string{"dir", "out", "nonexistent"}
	fmt.Println(writeLines(path, lines))
	//7
	route := "config.txt"
	cfg, err := loadConfig(route)
	var pe *ParseError
	switch {
	case err == nil:
		fmt.Println(cfg)
	case errors.Is(err, os.ErrNotExist):
		fmt.Printf("file %s does not exist\n", route)
	case errors.Is(err, ErrEmptyConfig):
		fmt.Printf("file %s is empty\n", route)
	case errors.As(err, &pe):
		fmt.Printf("unwrapping error, path %s: %v\n", pe.Line, pe.Err)
	default:
		fmt.Println("unknown error:", err)
	}
}

func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age{%q}: %w", s, err)
	} else if n < 0 {
		return 0, fmt.Errorf("parse age{%q}: %w", s, ErrNegativeAge)
	}
	return n, nil
}
func describe(err *ValidationError) {
	fmt.Println(err.Error())
}
func countLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	var count int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("scan %s: %w", path, err)
	}
	return count, nil
}
func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}
func badValidate(n int) error {
	var ve *ValidationError
	if n < 0 {
		ve = &ValidationError{Field: "n", Msg: "must be >= 0"}
	}
	return ve
}
func goodValidate(n int) error {
	if n < 0 {
		return &ValidationError{Field: "n", Msg: "must be >= 0"}
	}
	return nil
}
func writeLines(path string, lines []string) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", path, cerr)
		}
	}()
	for _, line := range lines {
		if _, werr := fmt.Fprintln(file, line); werr != nil {
			return fmt.Errorf("write line %s: %w", line, werr)
		}
	}
	return nil
}
func loadConfig(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", path, cerr)
		}
	}()
	var count int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return nil, ErrEmptyConfig
	}
	var str = strings.Contains(path, "=")
	var n int
	if !str {
		return nil, &ParseError{Line: n, Err: ErrEmptyConfig}
	}
	return nil, err
}
