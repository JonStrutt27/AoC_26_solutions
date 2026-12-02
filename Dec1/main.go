package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("cant open")
	}
	defer f.Close()

	numbers := make(map[string]int)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		numbers[scanner.Text()]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	results := make([]string, 0, 3)
	minResults := make([]string, 0, 3)

	for key, value := range numbers {
		switch {
		case value >= 10:
			fmt.Printf("Key: %s, value: %v\n", key, value)
		case value >= 9:
			fmt.Printf("Key: %s, value: %v\n", key, value)
		case value >= 8:
			fmt.Printf("Key: %s, value: %v\n", key, value)
		case value >= 7:
			fmt.Printf("Key: %s, value: %v\n", key, value)
			results = append(results, key)
		case value >= 6:
			fmt.Printf("Key: %s, value: %v\n", key, value)
			results = append(results, key)
		case value == 1:
			fmt.Printf("Key: %s, value: %v\n", key, value)
			minResults = append(minResults, key)
		case value == 2:
			fmt.Printf("Key: %s, value: %v\n", key, value)
			minResults = append(minResults, key)
		}
	}
	var a, b, c int
	if len(results) == 3 {
		a, _ = strconv.Atoi(results[0])
		b, _ = strconv.Atoi(results[1])
		c, _ = strconv.Atoi(results[2])

	}
	var x, y, z int
	if len(results) == 3 {
		x, _ = strconv.Atoi(minResults[0])
		y, _ = strconv.Atoi(minResults[1])
		z, _ = strconv.Atoi(minResults[2])

	}
	fmt.Println("Highest results:")
	fmt.Println(a * b * c)

	fmt.Println("Lowest results:")
	fmt.Println(x * y * z)

}
