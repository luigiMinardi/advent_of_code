package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func thinking() {
	/*
		3
		rgb*4
		rgbrgbrgbr
		0123456789

		2
		vr*2
		?rv
		012

		5
		oyyvy*2
		o??v???y
		01234567

		4
		vvbg*2
		??bg?v??
		01234567

		1
		b*8
		??b?????
		01234567

		1
		b*3
		???
		012
	*/

	foo := map[rune][]int{}
	//3
	// diff algorithm when no '?' where we just find the minimum N and repeat it
	// in order, might need to bruteforce?
	foo['r'] = []int{0, 3, 6, 9}
	foo['g'] = []int{1, 4, 7}
	foo['b'] = []int{2, 5, 8}

	//2
	// largest is 'v', minimum N is 2 letters, setting 'v' as 0 dont overlap.
	foo['?'] = []int{0}
	foo['r'] = []int{1}
	foo['v'] = []int{2}

	//5
	// "o" is at the 0th "i" (index) and we have 3 letters as our N (o,v,y)
	// focus on the 'y' as it's the largest index found.
	// we know that we will need more that 3 reps cuz to reach 7i (last/largest
	// index of the given letters) with a 3 letter sequence y needed to be the
	// 1st (0i) and thats a fixed position (o is there). So we will need to
	// check for those overlaps in the code before looping.
	// with 4 reps to reach 7i "y" would need to be the 4rd item (3i) so also a
	// fixed position, so needing then to be the 3th position of a 5 leter word.
	// o?yv?o?y | v?
	// 01234567
	// o??v???y
	// 01234567
	foo['o'] = []int{0}
	foo['?'] = []int{1, 2, 4, 5, 6}
	foo['v'] = []int{3}
	foo['y'] = []int{7}

	//4
	// "v" is the largest letter, minimum N is 3, to reach 5i with a 3 letter
	// rep we need "v" as the 3rd position (2nd index), not possible cuz "b" is
	// fixed there
	// ??v??v
	// 01234567
	// ??bg?v??
	// so we try with N as 4, and "v" as 1i
	// ?vbg?vbg
	// 01234567
	// ??bg?v??
	foo['?'] = []int{0, 1, 4, 6, 7}
	foo['b'] = []int{2}
	foo['g'] = []int{3}
	foo['v'] = []int{5}

	//1
	// if only ? + 1 letter just count as 1 and go to the next line
	foo['?'] = []int{0, 1, 3, 4, 5, 6, 7}
	foo['b'] = []int{2}
	//1
	// if only ? just count as 1 and go to the next line
	foo['?'] = []int{0, 1, 2}
}

type Barcode struct {
	lettersIdx     map[rune][]int
	letters        []rune
	unknownsIdx    []int
	lastLetterIdx  int
	lettersCounter int
	lenText        int
	hasUnknown     bool
	text           []rune
}

func equalIgnoringUnkonwn(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] == '\x00' || b[i] == '\x00' {
			continue
		}
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	scanner := bufio.NewScanner(file)

	instructions := 0
	for scanner.Scan() {
		barcode := Barcode{
			lettersIdx: make(map[rune][]int),
		}
		text := scanner.Text()
		barcode.lenText = len(text)
		barcode.text = []rune(text)
		for i, v := range text {
			if v != '?' {
				if barcode.lettersIdx[v] == nil {
					barcode.lettersCounter++
					barcode.letters = append(barcode.letters, v)
				}
				barcode.lettersIdx[v] = append(barcode.lettersIdx[v], i)
				barcode.lastLetterIdx = i
			} else {
				barcode.hasUnknown = true
				barcode.unknownsIdx = append(barcode.unknownsIdx, i)
				barcode.text[i] = '\x00'
			}
		}
		if len(barcode.letters) <= 1 {
			instructions += 1
		} else {
			clone := make([]rune, len(barcode.text))
			copy(clone, barcode.text)
			for _, idx := range barcode.unknownsIdx {
				if idx < len(clone) {
					clone[idx] = barcode.text[barcode.lastLetterIdx]
				}
			}
			for i := len(barcode.letters); i <= barcode.lastLetterIdx; i++ {
				res := strings.Repeat(string(clone[:i]), barcode.lenText/barcode.lettersCounter+1)
				info := equalIgnoringUnkonwn([]rune(res[:barcode.lenText]), barcode.text)
				if info {
					instructions += i
					break
				}
			}

		}
	}
	fmt.Println(instructions)
}
