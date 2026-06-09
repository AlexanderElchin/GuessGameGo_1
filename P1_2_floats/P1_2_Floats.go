package main

import (
	"fmt"
	"reflect"
)

func main() {
	var value = 10.1
	fmt.Println(reflect.TypeOf(value)) // float64
	fmt.Println(value) // 10.1
	value = .21
	fmt.Println(value) // 0.21
	value = 1.21e2
	fmt.Println(value) // 121
	value = 1e-1
	fmt.Println(value) // 0.1
	// 0.0 - поумолчанию
}

