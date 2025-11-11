package main

import (
	"errors"
	"fmt"
)

func main() {
	// 7 ьандау
	tandau(false)
	tandau("Нурашка")
	tandau(1.77)

	// 15. нил
	var empty interface{}
	nnil(empty)
	nnil("нурайка")

	//еррор
	result, err := nn(4)
	if err != nil {
		fmt.Println("Қате:", err)
	} else {
		fmt.Println("Нәтиже:", result)
	}
}

func tandau(value interface{}) {
	switch value.(type) {
	case int:
		fmt.Println("int")
	case string:
		fmt.Println("string")
	case float64:
		fmt.Println("float")
	default:
		fmt.Println("басқа тип")
	}
}

func nnil(i interface{}) {
	if i == nil {
		fmt.Println("Empty interface")
	} else {
		fmt.Println("Бос емес")
	}
}
func nn(n int) (int, error) {
	if n == 0 {
		return 0, errors.New("0-болмайды")
	}
	return n * 2, nil
}
