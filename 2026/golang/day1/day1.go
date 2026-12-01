package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type Container struct {
	id      int
	counter int
	index   int
}

type ContainerCounterHeap []*Container

func (c ContainerCounterHeap) Len() int { return len(c) }
func (c ContainerCounterHeap) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return c[i].counter > c[j].counter
}
func (c ContainerCounterHeap) Swap(i, j int) {
	c[i], c[j] = c[j], c[i]
	c[i].index = i
	c[j].index = j
}
func (c *ContainerCounterHeap) Push(x any) {
	n := len(*c)
	container := x.(*Container)
	container.index = n
	*c = append(*c, container)
}
func (c *ContainerCounterHeap) Pop() any {
	old := *c
	n := len(old)
	container := old[n-1]
	old[n-1] = nil       // for GC clean up
	container.index = -1 // make sure we wont access it again
	*c = old[0 : n-1]
	return container
}

type ContainerCounter struct {
	heap ContainerCounterHeap
	ids  map[int]*Container
}

func (cc *ContainerCounter) Add(id int) {
	if c, exists := cc.ids[id]; exists {
		c.counter++
		heap.Fix(&cc.heap, c.index)
		return
	}
	c := &Container{
		id:      id,
		counter: 1,
	}
	cc.ids[id] = c
	heap.Push(&cc.heap, c)
}

func (cc *ContainerCounter) AddUnInitializedHeap(id int) {
	if c, exists := cc.ids[id]; exists {
		c.counter++
		return
	}
	c := &Container{
		id:      id,
		counter: 1,
		index:   len(cc.heap),
	}
	cc.ids[id] = c
	cc.heap = append(cc.heap, c)
}

func part1() {
	file, err := os.Open("example.txt")
	if err != nil {
		fmt.Println(err)
	}

	scanner := bufio.NewScanner(file)
	cc := &ContainerCounter{
		heap: make(ContainerCounterHeap, 0),
		ids:  make(map[int]*Container),
	}

	for scanner.Scan() {
		text := scanner.Text()
		n, err := strconv.Atoi(text)
		if err != nil {
			panic(fmt.Sprintf("string conversion gone wrong on string, %w", n))
		}
		cc.AddUnInitializedHeap(n)
	}
	heap.Init(&cc.heap)

	v1 := heap.Pop(&cc.heap).(*Container)
	v2 := heap.Pop(&cc.heap).(*Container)
	v3 := heap.Pop(&cc.heap).(*Container)
	fmt.Println(v1.id * v2.id * v3.id)
}

func main() {
	part1()
}
