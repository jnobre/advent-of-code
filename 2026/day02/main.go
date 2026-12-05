package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const colors = "roygbv"
const cycle = len(colors)

func solve(program string) (int64, int64, error) {
	var distance int64
	previous, minPositive := 0, cycle

	for i := 0; i < len(program); i++ {
		current := strings.IndexByte(colors, program[i])
		if current < 0 {
			return 0, 0, fmt.Errorf("invalid instruction at %d: %q", i, program[i])
		}

		distance += int64((current-previous+cycle-1)%cycle + 1)
		previous = current

		if current > 0 && current < minPositive {
			minPositive = current
		}
	}

	// All moves can be full cycles except for the unavoidable offset
	maximum := int64(cycle)*int64(len(program)) - int64(cycle-minPositive)
	return distance, maximum, nil
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	part1, part2, err := solve(strings.TrimSpace(string(data)))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part 1: %d\nPart 2: %d\n", part1, part2)
}

