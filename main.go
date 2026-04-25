package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Guessing game")
	fmt.Println("A random number will be drawn. Try to guess the number. The number is an integer between 0 and 100")

	x := rand.Int64N(101)
	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := range guesses {
		fmt.Println("What is your guess?")
		scanner.Scan()
		guess := scanner.Text()

		guess = strings.TrimSpace(guess)

		guessInt, err := strconv.ParseInt(guess, 10, 64)

		if err != nil {
			fmt.Println("Your guess must be an integer number")
			return
		}

		switch {
		case guessInt < x:
			fmt.Println("You failed. The guess number is greater than ", guessInt)
		case guessInt > x:
			fmt.Println("You failed. The guess number is less than ", guessInt)
		case guessInt == x:
			fmt.Printf(
				"Congratulations, you guessed the number! The correct number was %d.\n"+
					"Your attempts count was: %v.\n"+
					"These were your guesses: %v.\n",
				x, i+1, guesses[:i],
			)
			return
		}
		guesses[i] = guessInt
	}
	fmt.Printf(
		"Unfortunately, you failed to guess the number. The correct number was %d.\n"+
			"Your attempts count was: %v.\n"+
			"These were your guesses: %v.\n", x, 10, guesses,
	)
}
