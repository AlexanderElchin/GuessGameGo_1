/* package main

import (
	"fmt"
	"time"
)

func main() {
	var now time.Time = time.Now()
	var year int = now.Year()
	fmt.Println(year)
	fmt.Println(time.Now())

}


package main

import (
	"fmt"
	"strings"
)

func main() {
	broken := "G# r#cks!"
	replacer := strings.NewReplacer("#", "o")
	fixed := replacer.Replace(broken)
	fmt.Println(fixed)
}

package main // вариант 1 - с пустым идентификатором(используется как заполнитель для кода ошибки)

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	fmt.Print("Enter a grade: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	fmt.Println(input)
}
	
package main

import(
	"fmt"
	"bufio"
	"os"
	"log"
)

func main() {
	fmt.Print("Enter a grade: ")
	reader := bufio.NewReader(os.Stdin)
	input,err := reader.ReadString('\n')
	log.Fatal(err)
	fmt.Print(input)
}


package main

import (
	"fmt"
	"bufio"
	"os"
	"log"
)

func main() {
	fmt.Print("Enter a grade: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(input)
}


package main

import(
	"fmt"
	"log"
	"os"
)

func main() {
	fileInfo, err := os.Stat("my.text")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(fileInfo.Size())
}

*/

package main

import (
	"bufio"
	"log"
	"os"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Print("Enter a grade: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	input = strings.TrimSpace(input)
	grade, err := strconv.ParseFloat(input, 64)
	if err != nil {
		log.Fatal(err)
	}
	
	var status string
	if grade >= 60 {
		status = "passing"
	} else {
		status = "failing"
	}
	fmt.Println("A grade of", grade, "is", status)
}
