package main

import "fmt"

func main() {
	var value = '₽'
	fmt.Println(value) // 8381
	fmt.Printf("Character: %c\n", value) // Character: ₽ 
	value = '\u2318'
	fmt.Println(value) // 8984
	fmt.Printf("Character^ %c\n", value) // Charecter: ⌘
}