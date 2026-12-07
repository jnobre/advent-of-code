package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type point struct{ x, y int }
type graph map[int][]int

func readGraph(r io.Reader) (graph, error) {
	g := make(graph)
	s := bufio.NewScanner(r)
	for line := 1; s.Scan(); line++ {
		text := strings.TrimSpace(s.Text())
		if text == "" {
			continue
		}
		left, right, ok := strings.Cut(text, "-")
		a, err := strconv.Atoi(strings.TrimSpace(left))
		if !ok || err != nil || a <= 0 {
			return nil, fmt.Errorf("invalid light on line %d", line)
		}
		for _, field := range strings.Split(right, ",") {
			b, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil || b <= 0 || a == b {
				return nil, fmt.Errorf("invalid connection on line %d", line)
			}
			if slices.Contains(g[a], b) {
				continue
			}
			if len(g[a]) == 4 || len(g[b]) == 4 {
				return nil, fmt.Errorf("degree exceeds four on line %d", line)
			}
			g[a] = append(g[a], b)
			g[b] = append(g[b], a)
		}
	}
	return g, s.Err()
}

func bfs(g graph, start int) map[int]int {
	dist := make(map[int]int, len(g))
	dist[start] = 0
	queue := make([]int, 1, len(g))
	queue[0] = start
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for _, v := range g[u] {
			if _, seen := dist[v]; !seen {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// embed uses distances from two adjacent corners to recover coordinates.
func embed(g graph) (map[int]point, int, error) {
	n := int(math.Sqrt(float64(len(g))))
	if n < 3 || n%2 == 0 || n*n != len(g) {
		return nil, 0, fmt.Errorf("expected an odd square grid of side >= 3")
	}
	var corners []int
	for id, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		return nil, 0, fmt.Errorf("expected four corners")
	}
	slices.Sort(corners)
	l := n - 1
	da := bfs(g, corners[0])
	if len(da) != len(g) {
		return nil, 0, fmt.Errorf("disconnected graph")
	}
	b := 0
	for _, c := range corners[1:] {
		if da[c] == l {
			b = c
			break
		}
	}
	if b == 0 {
		return nil, 0, fmt.Errorf("no adjacent corner")
	}
	db := bfs(g, b)
	coords := make(map[int]point, len(g))
	occupied := make(map[point]bool, len(g))
	center := 0
	for id := range g {
		// da = x+y; db = L-x+y.
		num := da[id] - db[id] + l
		x := num / 2
		y := da[id] - x
		p := point{x, y}
		if num%2 != 0 || x < 0 || x >= n || y < 0 || y >= n || occupied[p] {
			return nil, 0, fmt.Errorf("invalid grid coordinate for light %d", id)
		}
		coords[id], occupied[p] = p, true
		if x == l/2 && y == l/2 {
			center = id
		}
	}
	// Verify the embedding describes the complete grid, not just its distances.
	for id, neighbors := range g {
		p := coords[id]
		degree := 4
		if p.x == 0 || p.x == l {
			degree--
		}
		if p.y == 0 || p.y == l {
			degree--
		}
		if len(neighbors) != degree {
			return nil, 0, fmt.Errorf("incorrect degree for light %d", id)
		}
		for _, v := range neighbors {
			q := coords[v]
			if abs(p.x-q.x)+abs(p.y-q.y) != 1 {
				return nil, 0, fmt.Errorf("nonorthogonal connection %d-%d", id, v)
			}
		}
	}
	return coords, center, nil
}

func (p point) add(q point) point { return point{p.x + q.x, p.y + q.y} }
func (p point) sub(q point) point { return point{p.x - q.x, p.y - q.y} }

// orient enumerates the eight signed permutations of two axes.
func orient(p point, k int) point {
	if k&4 != 0 {
		p.x, p.y = p.y, p.x
	}
	if k&1 != 0 {
		p.x = -p.x
	}
	if k&2 != 0 {
		p.y = -p.y
	}
	return p
}

func locate(coords map[int]point, anchors [3]point, target int) (point, error) {
	var source [3]point
	for i := range source {
		p, ok := coords[i+1]
		if !ok {
			return point{}, fmt.Errorf("missing anchor %d", i+1)
		}
		source[i] = p
	}
	p, ok := coords[target]
	if !ok {
		return point{}, fmt.Errorf("missing target %d", target)
	}

	var answer point
	matches := 0
	for k := 0; k < 8; k++ {
		shift := anchors[0].sub(orient(source[0], k))
		if orient(source[1], k).add(shift) != anchors[1] ||
			orient(source[2], k).add(shift) != anchors[2] {
			continue
		}
		candidate := orient(p, k).add(shift)
		if matches > 0 && candidate != answer {
			return point{}, fmt.Errorf("ambiguous target coordinates")
		}
		answer = candidate
		matches++
	}
	if matches == 0 {
		return point{}, fmt.Errorf("no orientation matches the anchors")
	}
	return answer, nil
}

func main() {
	example := flag.Bool("example", false, "use the example's anchors and target")
	part1Only := flag.Bool("part1", false, "only find the center light")
	flag.Parse()
	g, err := readGraph(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	coords, center, err := embed(g)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 1: %d\n", center)
	if *part1Only {
		return
	}
	anchors := [3]point{{47, 30}, {29, 59}, {56, 35}}
	target := 2026
	if *example {
		anchors = [3]point{{11, 20}, {10, 22}, {12, 20}}
		target = 7
	}
	p, err := locate(coords, anchors, target)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 2: %d,%d\n", p.x, p.y)
}