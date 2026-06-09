package main

import (
	"fmt"
	"maps"
)

/*
func main() {
	str := "my string"
	newStr := `my new \nstr`
	fmt.Println(str)
	fmt.Println(newStr)

	multipleLineString := `Опа// объявляем многостраничную строку
	multiple Line
	string`
	fmt.Println((multipleLineString))
}
*/

func main() {
	str1 := "ab"
	str2 := "cd"
	src := map[string] int{
		"a":1,
		"b":2,
		"c":3,
	}
	dst := make(map[string]int)
	maps.Copy(dst,src)
	fmt.Println(str1 + " " + str2) // ab cd
	fmt.Println(len(str1 + " " + str2)) // 5
	fmt.Println(dst) 
}