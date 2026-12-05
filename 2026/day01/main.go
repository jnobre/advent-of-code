package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)


func readCounts(r io.Reader) (map[int64]int, error) {
	counts := make(map[int64]int)
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		id, err := strconv.ParseInt(scanner.Text(), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid ID %q: %w", scanner.Text(), err)
		}
		counts[id]++
	}
	return counts, scanner.Err()
}

type entry struct {
	id    int64
	count int
}

func insert(best []entry, candidate entry, better func(entry, entry) bool) {
	for i := range best {
		if best[i].count == 0 || better(candidate, best[i]) {
			copy(best[i+1:], best[i:])
			best[i] = candidate
			return
		}
	}
}

func solve(counts map[int64]int) (int64, int64, error) {
	if len(counts) < 3 {
		return 0, 0, fmt.Errorf("need at least three distinct IDs")
	}
	var most, least [3]entry
	for id, count := range counts {
		e := entry{id, count}
		insert(most[:], e, func(a, b entry) bool {
			if a.count == b.count {
				return a.id < b.id
			}
			return a.count > b.count
		})
		insert(least[:], e, func(a, b entry) bool {
			if a.count == b.count {
				return a.id < b.id
			}
			return a.count < b.count
		})
	}
	return most[0].id * most[1].id * most[2].id,
		least[0].id * least[1].id * least[2].id, nil
}

func run(r io.Reader, w io.Writer) error {
	counts, err := readCounts(r)
	if err != nil {
		return err
	}
	p1, p2, err := solve(counts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Part 1: %d\nPart 2: %d\n", p1, p2)
	return err
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
