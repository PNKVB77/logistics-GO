package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
)

// В GO ошибка не исключение, а одно из значений, которое можно проверить. Плюсы: можно явно отследить, где произошла ошибка
/*
Способы создания ошибок:
	errors: errors.New("your error")
	log: log.Fatal(err) - останавливает прогу
	fmt: fmt.Errorf("your error %v", err)
	Сигнальные ошибки: var Err... = errors.New("your error")
	fmt.Errorf("%w") - оборачивание ошибки
*/
//Custom Errors
type ValidationErr struct {
	Field string
	Msg   string
}

var ErrNotFound = errors.New("not found")

func (e *ValidationErr) Error() string {
	return fmt.Sprintf("validation field on %q:%s", e.Field, e.Msg)
}
func main() {
	result, err := divideByZero(10, 2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)
	if result, err := divideByZero(16, 2); err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(result)
	}
	if result, err := strconv.Atoi("123"); err != nil {
		log.Fatal(fmt.Errorf("invalid data for Atoi: %w", err))
	} else {
		fmt.Println(result)
	}
	//if err := loadConfig("config.yaml"); err != nil {
	//	log.Fatal(err)
	//}
	error := &ValidationErr{
		Field: "field",
		Msg:   "field is required",
	}
	fmt.Println(error)
	// errors.Is - ищет в цепочке ошибку, равной сигнальной ошибке (целевое значение)
	// Errors.As - Ищет в цепочке ошибку нужного типа и записывает её в переменную, чтобы получить доступ к полям
	for _, id := range []int{0, 404, 1} {
		err := findUser(id)
		var ve *ValidationErr
		switch {
		case err == nil:
			fmt.Println(id, "is valid")
		case errors.Is(err, ErrNotFound):
			fmt.Println(id, "not found", err)
		case errors.As(err, &ve):
			fmt.Println(id, "bad field", ve.Field, ve.Msg)
		default:
			fmt.Println(id, "other error", err)
		}
	}

}
func divideByZero(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}
func loadConfig(fileName string) error {
	f, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("error opening file: %s -- %w", fileName, err)
	}
	defer f.Close()

	return nil
}
func findUser(id int) error {
	switch id {
	case 0:
		return &ValidationErr{Field: "id --", Msg: "id is zero"}
	case 404:
		return fmt.Errorf("user not found: %d -- %w", id, ErrNotFound)
	}
	return nil
}
