package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

const (
	start = 50
)

type Dial struct {
	Count            int
	ZeroCount        int
	InstructionCount int
}

func (d *Dial) Turn(direction string, amount int) {
	start := d.Count
	var next int
	switch direction {
	case "L":
		next = start - amount
	case "R":
		next = start + amount
	default:
		log.Fatalf("direction '%s' not supported", direction)
	}
	d.Count = mod(next, 100)
	if d.Count == 0 {
		d.ZeroCount++
	}
	d.InstructionCount++
}

func main() {
	dial := Dial{Count: start}
	fmt.Printf("current: %d\n", dial.Count)

	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		instruction := scanner.Text()

		if len(instruction) == 0 {
			break
		}

		dir := instruction[0]
		amountStr := instruction[1:]
		amount, err := strconv.Atoi(amountStr)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(instruction)
		dial.Turn(string(dir), amount)
		fmt.Printf("current: %d\n", dial.Count)
		fmt.Printf("instructions: %d\n", dial.InstructionCount)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("zeros: %d\n", dial.ZeroCount)
}

func mod(a, n int) int {
	return ((a % n) + n) % n
}
