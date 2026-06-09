// var имя_переменной тип_переменной
//package main

//import "fmt"

/*func main() {
	var value int
	fmt.Println(value)
}
*/

/*
func main() {
	var value1, value2 = 10,20
	fmt.Print(value1,value2)
}
*/
/*
func main() {
	var (
	name string age int location string
	)
	var (
	name = "Alex" age = "22" location = "SPb", 2
	)
	var name, location, age = "Alex", "SPb", 22
	var (
	name, location, age = "Alex", "SPb", 22
	)
}
*/
/*
func main() {
	value := 10 
	name, location, age := "Alex", "SPb", 22
	fmt.Println(value)
	fmt.Println(name, location, age)
}
*/
///// Задачки ниже! 

/*package main

import "fmt"

func main() {
	var a int
	var b string
	var c bool

	fmt.Println(a,b,c)
} // число, строка, тру
*/

/*package main

import "fmt"

func main () {
	var age int
	var name string
	var price float64
	var isActive bool

	fmt.Printf("age: %d, name : %q, price: %2.f, isActive: %t\n", age, name, price, isActive)
}
*/


package main

import "fmt"

func main() {
	var(
		firstName string = "Ivan"
		lastName string = "Petrov"
		age int = 30
		solary float64 = 500000.50
		isEmployed bool = true
	)
		fmt.Println(firstName, lastName, age, solary, isEmployed)
}
