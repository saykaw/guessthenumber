package main

import (
	"fmt"
	"math/rand/v2"

	"github.com/saykaw/guessthenumber/utils"
)

func main() {

	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")

	chances := utils.SelectLevel()

	println("Let's start the game!")

	number := rand.IntN(100) + 1
	var numberOfGuess int = 0
	var isWinner bool = false

	for chances > 0 {
		var guess int

		fmt.Println("Enter your guess:")
		fmt.Scan(&guess)

		numberOfGuess++

		if guess == number {
			fmt.Printf("Congratulations! You guessed the correct number in %v attempts.\n", numberOfGuess)
			isWinner = true
			break
		} else {
			if guess < number {
				fmt.Printf("Incorrect! The number is greater than %v.\n", guess)
			} else {
				fmt.Printf("Incorrect! The number is less than %v.\n", guess)
			}
		}

		chances--
	}

	if !isWinner {
		fmt.Printf("Sorry, you've used all your chances. The correct number was %v.\n", number)
	}

}
