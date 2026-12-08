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

	start := byte('r')
	for _, l := range word {
		counter += walk(start, byte(l))
		start = byte(l)
	}
	return counter
}

func mergeSort(text []byte) []byte {
	if len(text) < 2 {
		return text
	}
	mergeLeft := mergeSort(text[len(text)/2:])
	mergeRight := mergeSort(text[:len(text)/2])
	return merge(mergeLeft, mergeRight)
}

func merge(left, right []byte) []byte {
	var final []byte
	order := make(map[byte]int, 6)
	order['r'] = 1
	order['v'] = 2
	order['b'] = 3
	order['g'] = 4
	order['y'] = 5
	order['o'] = 6

	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if order[left[i]] <= order[right[j]] {
			final = append(final, left[i])
			i++
		} else {
			final = append(final, right[j])
			j++
		}
	}
	for i < len(left) {
		final = append(final, left[i])
		i++
	}
	for j < len(right) {
		final = append(final, right[j])
		j++
	}
	return final
}

func main() {
	/*
		114 r
		111 o
		121 y
		103 g
		98 b
		118 v

		to

		114 r
		118 v
		98 b
		103 g
		121 y
		111 o
	*/
	fmt.Println(fullWalk("roygbv"))
	fmt.Println(fullWalk("vbgyor"))
	fmt.Println(fullWalk("vvvvvv"))
	fmt.Println(fullWalk("roygbvroygbvroygbv"))
	fmt.Println(fullWalk(string(mergeSort([]byte("roygbvroygbvroygbv")))))
	fmt.Println(fullWalk("rrrvvvbbbgggyyyooo"))

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		fmt.Println(fullWalk(text))
		fmt.Println(fullWalk(string(mergeSort([]byte(text)))))
	}
}
