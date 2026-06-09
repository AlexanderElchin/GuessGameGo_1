/*package main

import(
	"fmt"
)

func main() {
	fmt.Println("Cannoball!!!!")
}
*/

/*
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!", "Hello,\nGo!", "\nHello, \tGo!")
	fmt.Println("Quotes: \"\"")
	fmt.Println("Backslash: \\")
}
*/

/*
package main

import "fmt"

func main() {
	fmt.Println('A')
	fmt.Println('B')
	fmt.Println('Ж')
	fmt.Println('\t')
	fmt.Println('\n')
	fmt.Println('\\')

}
*/

/*
package main

import "fmt"

func main() {
	fmt.Println(42)
	fmt.Println(3.1415)
	fmt.Println(1+2)
	fmt.Println(5.4 - 2.2)
	fmt.Println(3*4)
	fmt.Println(7.5 / 5)
	fmt.Println(4 < 6)
	fmt.Println(4 > 6)
	fmt.Println(2+2 == 5)
	fmt.Println(2+2 != 5)
	fmt.Println(4 <= 6)
	fmt.Println(4 >= 4)


}
*/

/*
package main

import (
	"fmt"
	"math"
	"strings"
)

func main() {
	fmt.Prinln(math.Floor("head first go"))
	fmt.Println(strings.Title(2.75))
}
// cannot use "head first go" (untyped string constant) as float64 value in argument to math.Floor
// cannot use 2.75 (untyped float constant) as string value in argument to strings.Title



package main

import(
	"fmt"
	"reflect"
)

func main(){
	fmt.Println(reflect.TypeOf(42)) //int
	fmt.Println(reflect.TypeOf(3.1415)) // float64
	fmt.Println(reflect.TypeOf(true)) // bool
	fmt.Println(reflect.TypeOf("Hello, Go!")) //string

	fmt.Println(reflect.TypeOf(25))
	fmt.Println(reflect.TypeOf(true))
	fmt.Println(reflect.TypeOf(5.2))
	fmt.Println(reflect.TypeOf(1))
	fmt.Println(reflect.TypeOf(false))
	fmt.Println(reflect.TypeOf(1.0))
	fmt.Println(reflect.TypeOf("hello"))

}
*/

package main

import (
	"fmt"
	//"reflect"
)

/*func main() {
	var quantiti int
	var length, width float64
	var customerName string

	quantiti = 4
	customerName = "Damon Cole"
	length, width = 1.2, 2.4

	fmt.Println(customerName)
	fmt.Println("has order", quantiti, "sheets")
	fmt.Println("each with an area of")
	fmt.Println(length*width, "square meters")
}
func main() {
	var quantiti = 4
	var length, width = 1.2, 2.4
	var customerName = "Damon Cole"
	var myInt int
	var myFloat float64
	var myString string
	var myBool bool
	fmt.Println(customerName)
	fmt.Println("has order", quantiti, "sheets")
	fmt.Println("each with an area of")
	fmt.Println(length*width, "square meters")
	fmt.Println(reflect.TypeOf(length))
	fmt.Println(reflect.TypeOf(width))
	fmt.Println(reflect.TypeOf(quantiti))
	fmt.Println(reflect.TypeOf(customerName))
	fmt.Println(myInt, myFloat) // нулевое значение 0 0
	fmt.Println(myString, myBool) // нулевое значение для стринг - пустая строка
}

func main() {
	
	var originalCount int = 10
	var eatenCount int = 4 

	fmt.Println("I started with", originalCount, "apples.")
	fmt.Println("Some jerk ate", eatenCount, "apples.")
	fmt.Println("There are",originalCount - eatenCount, "apples left.")

}
*/

func main() {
	quantity := 4
	length, width := 1.2, 2.4
	customerName := "Damon Cole"

	fmt.Println(customerName)
	fmt.Println("has ordered", quantity, "sheets")
	fmt.Println("each with an area of")
	fmt.Println(length*width, "square meters")

}


