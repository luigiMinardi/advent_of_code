package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func part1(fileName string) int {
	// batteries joltage value from 1 to 9
	// batteries are in banks; each line is a bank
	// you need to turn on exactly two batteries per line
	// line joltage is formed by the two batteries turned on
	// find the largest possible joltage each bank can produce
	// what is the total output joltage (sum of all banks joltage)

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println(err)
	}

	scanner := bufio.NewScanner(file)
	total := 0

	for scanner.Scan() {
		decimal := 0
		unity := 0
		unityIdx := 0
		bank := scanner.Text()
		for i := range bank {
			jolt := int(bank[i] - '0')
			if jolt > decimal && i != len(bank)-1 {
				decimal = jolt
				if unityIdx < i {
					unity = 0
				}
			} else if jolt > unity {
				unity = jolt
				unityIdx = i
			}
		}
		decimalStr := strconv.Itoa(decimal)
		unityStr := strconv.Itoa(unity)
		numStr := decimalStr + unityStr
		num, err := strconv.Atoi(numStr)
		if err != nil {
			fmt.Println(err)
		}
		total += num
	}
	return total
}

func main() {
	const EXAMPLE, INPUT = "example.txt", "input.txt"
	fmt.Println(part1(INPUT))
}
