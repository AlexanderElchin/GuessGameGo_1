package main // guess - игра, в которой игрок должен угадать случайное число.

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	seconds := time.Now().Unix()
	rand.Seed(seconds)
	target := rand.Intn(100) + 1
	fmt.Println("I have chosen a random number between 1 and 100")
	fmt.Println("Can u guess it?")

	reader := bufio.NewReader(os.Stdin)
	success := false
	for guesses := 0; guesses < 10; guesses++ {
		fmt.Println("U have", 10-guesses, "guesses left.")
		fmt.Print("Make a guess: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		input = strings.TrimSpace(input)
		guess,err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}
		if guess < target {
			fmt.Println("OOps. It was low")
		} else if guess > target  {
			fmt.Println("OOps. It was high")
		} else {
			success = true
			fmt.Println("Good job! U guessed it!")
			break
		}
	}

	if !success {
		fmt.Println("Sorry, you didnt guess my number, it was: ", target)
	}
}