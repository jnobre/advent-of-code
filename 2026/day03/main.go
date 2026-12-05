package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type point struct{ x, y int }

func readGrid(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 16*1024*1024)
	var grid []string
	for scanner.Scan() {
		row := scanner.Text()
		if len(row) == 0 || (len(grid) > 0 && len(row) != len(grid[0])) {
			return nil, fmt.Errorf("invalid width on row %d", len(grid)+1)
		}
		for i := 0; i < len(row); i++ {
			if row[i] != '#' && row[i] != '.' {
				return nil, fmt.Errorf("invalid cell at row %d, column %d", len(grid)+1, i+1)
			}
		}
		grid = append(grid, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("empty grid")
	}
	return grid, nil
}

func solve(grid []string) (part1, part2 int64) {
	h, w := len(grid), len(grid[0])
	var trees []point
	for y, row := range grid {
		for x := 0; x < w; x++ {
			if row[x] == '#' {
				trees = append(trees, point{x, y})
			}
		}
	}

	for i, a := range trees {
		maxSpan := min(w-1, h-1-a.y)
		for _, b := range trees[i+1:] {
			dx, dy := b.x-a.x, b.y-a.y
			if dy >= maxSpan {
				break
			}
			if dx <= 0 || dx+dy > maxSpan || dy > a.x {
				continue
			}

			if grid[a.y+dx][a.x-dy] != '#' ||
				grid[b.y+dx][b.x-dy] != '#' {
				continue
			}
			part2++
			if dy == 0 {
				part1++
			}
		}
	}
	return part1, part2
}

func main() {
	grid, err := readGrid(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	part1, part2 := solve(grid)
	fmt.Printf("Part 1: %d\nPart 2: %d\n", part1, part2)
}

