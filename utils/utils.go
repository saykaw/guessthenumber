package utils

import "fmt"

func SelectLevel() int {
	var level int
	fmt.Println("Please select the difficulty level:")
	fmt.Println("1. Easy (10 chances)")
	fmt.Println("2. Medium (5 chances)")
	fmt.Println("3. Hard (3 chances)")

	fmt.Scan(&level)

	var chances int
	switch level {
	case 1:
		chances = 10
		println("Great! You have selected Easy difficulty level.")
	case 2:
		chances = 5
		println("Great! You have selected Medium difficulty level.")
	case 3:
		chances = 3
		println("Great! You have selected Hard difficulty level.")
	default:
		fmt.Println("Invalid level selected. Defaulting to Easy level.")
		chances = 10
	}
	return chances
}
