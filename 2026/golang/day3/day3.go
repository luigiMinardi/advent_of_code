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

func findSquaresWithDiagonals(trees map[int]map[int]struct{}, width, height int) int {
	squares := 0
	for y := range trees {
		for x := range trees[y] { // y0, x1
			for nextX := x + 1; nextX <= width; nextX++ {
				if _, exits := trees[y][nextX]; exits {
					if _, exits := trees[y+nextX-x][x]; exits {
						if _, exists := trees[y+nextX-x][nextX]; exists {
							squares += 1
						}
					}
				}
			}
			for nextY := y + 1; nextY <= height; nextY++ {
				for nextYx := 0; nextYx < x; nextYx++ { // top left y1, x4
					if _, exists := trees[nextY][nextYx]; exists { // bottom left y2, x1
						xDiff := x - nextYx
						yDiff := nextY - y
						if _, exists := trees[nextY+xDiff][nextYx+yDiff]; exists { // bottom right y4, x3
							if _, exists := trees[y+xDiff][x+yDiff]; exists { // top right
								squares += 1
							}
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
	y--
	fmt.Println(findSquaresWithDiagonals(trees, width, y))
}
