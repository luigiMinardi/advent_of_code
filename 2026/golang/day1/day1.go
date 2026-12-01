package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type Container struct {
	id       int
	counter  int
	maxIndex int
	minIndex int
}

type ContainerCounterMaxHeap []*Container

func (c ContainerCounterMaxHeap) Len() int { return len(c) }
func (c ContainerCounterMaxHeap) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return c[i].counter > c[j].counter
}
func (c ContainerCounterMaxHeap) Swap(i, j int) {
	c[i], c[j] = c[j], c[i]
	c[i].maxIndex = i
	c[j].maxIndex = j
}
func (c *ContainerCounterMaxHeap) Push(x any) {
	n := len(*c)
	container := x.(*Container)
	container.maxIndex = n
	*c = append(*c, container)
}
func (c *ContainerCounterMaxHeap) Pop() any {
	old := *c
	n := len(old)
	container := old[n-1]
	old[n-1] = nil          // for GC clean up
	container.maxIndex = -1 // make sure we wont access it again
	*c = old[0 : n-1]
	return container
}

type ContainerCounterMinHeap []*Container

func (c ContainerCounterMinHeap) Len() int { return len(c) }
func (c ContainerCounterMinHeap) Less(i, j int) bool {
	return c[i].counter < c[j].counter
}
func (c ContainerCounterMinHeap) Swap(i, j int) {
	c[i], c[j] = c[j], c[i]
	c[i].maxIndex = i
	c[j].maxIndex = j
}
func (c *ContainerCounterMinHeap) Push(x any) {
	n := len(*c)
	container := x.(*Container)
	container.maxIndex = n
	*c = append(*c, container)
}
func (c *ContainerCounterMinHeap) Pop() any {
	old := *c
	n := len(old)
	container := old[n-1]
	old[n-1] = nil          // for GC clean up
	container.maxIndex = -1 // make sure we wont access it again
	*c = old[0 : n-1]
	return container
}

type ContainerCounter struct {
	maxHeap ContainerCounterMaxHeap
	minHeap ContainerCounterMinHeap
	ids     map[int]*Container
}

func (cc *ContainerCounter) Add(id int) {
	if c, exists := cc.ids[id]; exists {
		c.counter++
		heap.Fix(&cc.maxHeap, c.maxIndex)
		heap.Fix(&cc.minHeap, c.minIndex)
		return
	}
	c := &Container{
		id:      id,
		counter: 1,
	}
	cc.ids[id] = c
	heap.Push(&cc.maxHeap, c)
	heap.Push(&cc.minHeap, c)
}

func (cc *ContainerCounter) AddUnInitializedHeap(id int) {
	if c, exists := cc.ids[id]; exists {
		c.counter++
		return
	}
	c := &Container{
		id:       id,
		counter:  1,
		maxIndex: len(cc.maxHeap),
		minIndex: len(cc.minHeap),
	}
	cc.ids[id] = c
	cc.maxHeap = append(cc.maxHeap, c)
	cc.minHeap = append(cc.minHeap, c)
}

func part1() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	scanner := bufio.NewScanner(file)
	cc := &ContainerCounter{
		maxHeap: make(ContainerCounterMaxHeap, 0),
		ids:     make(map[int]*Container),
	}

	for scanner.Scan() {
		text := scanner.Text()
		n, err := strconv.Atoi(text)
		if err != nil {
			panic(fmt.Sprintf("string conversion gone wrong on string, %w", n))
		}
		cc.AddUnInitializedHeap(n)
	}
	heap.Init(&cc.maxHeap)

	v1 := heap.Pop(&cc.maxHeap).(*Container)
	v2 := heap.Pop(&cc.maxHeap).(*Container)
	v3 := heap.Pop(&cc.maxHeap).(*Container)
	fmt.Println(v1.id * v2.id * v3.id)
}

func part2() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	scanner := bufio.NewScanner(file)
	cc := &ContainerCounter{
		minHeap: make(ContainerCounterMinHeap, 0),
		ids:     make(map[int]*Container),
	}

	for scanner.Scan() {
		text := scanner.Text()
		n, err := strconv.Atoi(text)
		if err != nil {
			panic(fmt.Sprintf("string conversion gone wrong on string, %w", n))
		}
		cc.AddUnInitializedHeap(n)
	}
	heap.Init(&cc.minHeap)

	v1 := heap.Pop(&cc.minHeap).(*Container)
	v2 := heap.Pop(&cc.minHeap).(*Container)
	v3 := heap.Pop(&cc.minHeap).(*Container)
	fmt.Println(v1.id * v2.id * v3.id)
}

func main() {
	part2()
}
