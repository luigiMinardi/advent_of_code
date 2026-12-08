package main

import (
	"bufio"
	"fmt"
	"os"
)

func findSquares(trees map[int]map[int]struct{}, width int) int {
	squares := 0
	for y := range trees {
		for x := range trees[y] {
			for nextX := x + 1; nextX <= width; nextX++ {
				if _, exits := trees[y][nextX]; exits {
					if _, exits := trees[y+nextX-x][x]; exits {
						if _, exists := trees[y+nextX-x][nextX]; exists {
							squares += 1
						}
					}
				}
			}
		}
	}
	return squares
}

func main() {
	trees := make(map[int]map[int]struct{})
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	scanner := bufio.NewScanner(file)

	y := 0
	width := -1
	for scanner.Scan() {
		text := scanner.Text()
		width = len(text) - 1
		for x, r := range text {
			if r == '#' {
				if trees[y] == nil {
					trees[y] = map[int]struct{}{}
				}
				trees[y][x] = struct{}{}
			}
		}
		y++
	}
	fmt.Println(findSquares(trees, width))
}
