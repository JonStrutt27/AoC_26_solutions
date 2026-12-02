package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	// roygbv repeating
	// Then need to evaluate how far they move

	// Start at red
	// roygbv
	route := "roygbv"

	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("Error opening")
	}

	// Read all to string and go one by one
	// over that string, and then compare it
	// to the other string
	routeLocation := 0
	distance := 0

	charMap := make(map[string]int)

	for _, char := range input {
		charMap[string(char)]++
	}

	for i := 0; i <= len(input)-1; i++ {
		if charMap[string(route[routeLocation])] > 0 {
			charMap[string(route[routeLocation])]--
			distance += 6
		} else {
			if routeLocation == 0 {
				routeLocation = len(route) - 1
			} else {
				routeLocation--
			}
			distance += 5
		}
		/* Part 1 solution
		if route[routeLocation] == input[i] {
			distance += 6
		} else {
			for {
				if routeLocation == len(route)-1 {
					routeLocation = 0
				} else {
					routeLocation++
				}
				distance++
				if route[routeLocation] == input[i] {
					break
				}
			}
		}*/
	}
	fmt.Println("Distance:", distance)
}
