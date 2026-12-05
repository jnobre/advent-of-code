package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type observation struct {
	index int
	color byte
}

type slot struct {
	period int
	color  byte
}

func minPeriod(barcode []byte) int {
	if len(barcode) == 0 {
		return 0
	}

	var known []observation
	for i, c := range barcode {
		if c != '?' {
			known = append(known, observation{i, c})
		}
	}
	if len(known) <= 1 {
		return 1
	}

	limit := known[len(known)-1].index - known[0].index + 1
	slots := make([]slot, limit)

nextPeriod:
	for k := 1; k < limit; k++ {
		for _, p := range known {
			s := &slots[p.index%k]

			if s.period != k {
				*s = slot{period: k, color: p.color}
			} else if s.color != p.color {
				continue nextPeriod
			}
		}
		return k
	}

	return limit
}

func solve(r io.Reader) (part1, part2 int, err error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 16*1024*1024)

	var joined []byte
	for line := 1; scanner.Scan(); line++ {
		barcode := scanner.Bytes()
		if len(barcode) == 0 {
			continue
		}
		for i, c := range barcode {
			switch c {
			case 'r', 'o', 'y', 'g', 'b', 'v', '?':
			default:
				return 0, 0, fmt.Errorf("invalid color at line %d, column %d: %q", line, i+1, c)
			}
		}
		part1 += minPeriod(barcode)
		joined = append(joined, barcode...)
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, err
	}
	if len(joined) == 0 {
		return 0, 0, fmt.Errorf("empty input")
	}

	return part1, minPeriod(joined), nil
}

func main() {
	part1, part2, err := solve(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 1: %d\nPart 2: %d\n", part1, part2)
}

