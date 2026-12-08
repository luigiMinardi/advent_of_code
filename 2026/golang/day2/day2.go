package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func walk(start, end byte) int {
	word := "roygbv"
	counter := 0
	startAt := strings.IndexByte(word, start)
	if startAt == -1 {
		fmt.Println(start, end, word)
		panic("walk started at -1")
	}
	check := word[startAt:]
	index := 1
	for true {
		if index >= len(check) {
			check = word
			index = 0
		}
		counter++
		if check[index] == end {
			break
		}
		index++
	}
	return counter
}

func fullWalk(word string) int {
	counter := 0

	start := []byte("r")[0]
	for _, l := range word {
		counter += walk(start, byte(l))
		start = byte(l)
	}
	return counter
}

func main() {
	fmt.Println(fullWalk("roygbv"))
	fmt.Println(fullWalk("vbgyor"))
	fmt.Println(fullWalk("vvvvvv"))

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		fmt.Println(fullWalk(text))
	}
}
