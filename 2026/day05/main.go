package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

const displayLimit = 9999

type button struct {
	op   byte
	a, b int64
}

func isDigit(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}

func parseButton(token string) (button, error) {
	if len(token) >= 3 && token[0] == '[' && token[len(token)-1] == ']' {
		s := token[1 : len(token)-1]
		switch {
		case s == "oct":
			return button{op: 'o'}, nil
		case s == "bksp":
			return button{op: 'b'}, nil
		case isDigit(s):
			return button{op: 'd', a: int64(s[0] - '0')}, nil
		case s[0] == '*' || s[0] == '/':
			n, err := strconv.ParseInt(s[1:], 10, 32)
			if err == nil && n >= 0 && (s[0] != '/' || n > 0) {
				return button{op: s[0], a: n}, nil
			}
		default:
			a, b, ok := strings.Cut(s, "->")
			if ok && isDigit(a) && isDigit(b) {
				return button{op: 'r', a: int64(a[0] - '0'), b: int64(b[0] - '0')}, nil
			}
		}
	}
	return button{}, fmt.Errorf("invalid button: %q", token)
}

func parseButtons(input string) ([]button, error) {
	var buttons []button
	for _, token := range strings.Fields(input) {
		b, err := parseButton(token)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, b)
	}
	if len(buttons) == 0 {
		return nil, fmt.Errorf("empty button list")
	}
	return buttons, nil
}

// apply computes the button's effect before any display limit.
// Arithmetic operands are at most MaxInt32; the caller checks overflow
// for the unrestricted three-press search.
func (b button) apply(v int64) int64 {
	switch b.op {
	case 'd':
		return 10*v + b.a
	case '*':
		return v * b.a
	case '/':
		return v / b.a
	case 'b':
		return v / 10
	case 'r':
		var result int64
		for place := int64(1); ; place *= 10 {
			digit := v % 10
			if digit == b.a {
				digit = b.b
			}
			result += digit * place
			v /= 10
			if v == 0 {
				return result
			}
		}
	case 'o':
		var result int64
		for place := int64(1); v > 0; place *= 10 {
			result += (v % 8) * place
			v /= 8
		}
		return result
	}
	panic("unknown button operation")
}

// part1 explores exactly the first three BFS layers, without a screen cap.
func part1(buttons []button) (int64, error) {
	seen := map[int64]bool{0: true}
	queue := []int64{0}
	var sum int64

	for depth, head := 0, 0; depth < 3 && head < len(queue); depth++ {
		end := len(queue)
		for ; head < end; head++ {
			v := queue[head]
			for _, b := range buttons {
				if b.op == '*' && b.a != 0 && v > math.MaxInt64/b.a {
					return 0, fmt.Errorf("part 1: multiplication overflow")
				}
				next := b.apply(v)
				if seen[next] {
					continue
				}
				if next > math.MaxInt64-sum {
					return 0, fmt.Errorf("part 1: sum overflow")
				}
				seen[next] = true
				queue = append(queue, next)
				sum += next
			}
		}
	}
	return sum, nil
}

// part2 explores the entire finite state space reachable from zero.
func part2(buttons []button) int64 {
	var seen [displayLimit + 1]bool
	seen[0] = true
	queue := make([]int64, 1, displayLimit+1)
	var sum int64

	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for _, b := range buttons {
			next := b.apply(v)
			// An oversized result is a self-loop: no new state.
			if next > displayLimit || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
			sum += next
		}
	}
	return sum
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	buttons, err := parseButtons(string(data))
	if err != nil {
		log.Fatal(err)
	}
	first, err := part1(buttons)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 1: %d\nPart 2: %d\n", first, part2(buttons))
}
