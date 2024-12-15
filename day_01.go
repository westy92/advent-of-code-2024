package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/emirpasic/gods/maps/hashmap"
	"github.com/emirpasic/gods/trees/binaryheap"
)

func day1() {
	day1part1()
	day1part2()
}

func day1part1() {
	println("Part 1:")
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanLines)
	total := 0
	leftHeap := binaryheap.NewWithIntComparator()
	rightHeap := binaryheap.NewWithIntComparator()
	for scanner.Scan() {
		text := scanner.Text()
		strs := strings.Fields(text)
		leftNum, _ := strconv.Atoi(strs[0])
		rightNum, _ := strconv.Atoi(strs[1])
		leftHeap.Push(leftNum)
		rightHeap.Push(rightNum)
	}

	for !leftHeap.Empty() {
		left, _ := leftHeap.Pop()
		right, _ := rightHeap.Pop()
		diff := abs(right.(int) - left.(int))
		total += diff
	}

	fmt.Println("Num:", total)
}

func day1part2() {
	println("Part 2:")
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanLines)
	total := 0
	leftHeap := binaryheap.NewWithIntComparator()
	m := hashmap.New()
	for scanner.Scan() {
		text := scanner.Text()
		strs := strings.Fields(text)
		leftNum, _ := strconv.Atoi(strs[0])
		rightNum, _ := strconv.Atoi(strs[1])
		leftHeap.Push(leftNum)
		num, exists := m.Get(rightNum)
		if exists {
			m.Put(rightNum, num.(int)+1)
		} else {
			m.Put(rightNum, 1)
		}
	}

	for !leftHeap.Empty() {
		left, _ := leftHeap.Pop()
		right, exists := m.Get(left)
		if exists {
			diff := left.(int) * right.(int)
			total += diff
		}
	}

	fmt.Println("Num:", total)
}
