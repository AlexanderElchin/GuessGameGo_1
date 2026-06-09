/*package main

import "fmt"

func main() {
	var value byte = 'd'
	fmt.Println(value) // 100
}
	*/

	package main

	import (
		"fmt"
		"reflect"
	)


	func main() {
		var value = 'd'
		fmt.Println(reflect.TypeOf(value)) // int32
	}