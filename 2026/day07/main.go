package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"sort"
	"strings"
)

// Points are immutable once published. big.Rat must not be shallow-copied.
type point [2]big.Rat

func (p *point) String() string {
	return p[0].RatString() + "," + p[1].RatString()
}

type rule struct {
	kind       byte // 'a': absolute, 'r': relative, 'm': midpoint
	name, a, b int
	offset     *point
}

type puzzle struct {
	ids   map[string]int
	rules []rule
}

func (p *puzzle) id(name string) int {
	if id, ok := p.ids[name]; ok {
		return id
	}
	id := len(p.ids)
	p.ids[name] = id
	return id
}

func validName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

func parsePoint(s string) (*point, error) {
	x, y, ok := strings.Cut(s, ",")
	if !ok {
		return nil, fmt.Errorf("invalid coordinate %q", s)
	}
	p := new(point)
	for i, text := range []string{x, y} {
		n, ok := new(big.Int).SetString(text, 10)
		if !ok {
			return nil, fmt.Errorf("invalid integer %q", text)
		}
		p[i].SetInt(n)
	}
	return p, nil
}

func readPuzzle(r io.Reader) (*puzzle, error) {
	p := &puzzle{ids: make(map[string]int)}
	scanner := bufio.NewScanner(r)
	for line := 1; scanner.Scan(); line++ {
		f := strings.Fields(scanner.Text())
		if len(f) == 0 {
			continue
		}
		bad := fmt.Errorf("invalid instruction at line %d: %q", line, scanner.Text())
		if len(f) < 4 || f[1] != "is" || !validName(f[0]) {
			return nil, bad
		}
		r := rule{name: p.id(f[0])}
		var err error
		switch {
		case len(f) == 4 && f[2] == "at":
			r.kind = 'a'
			r.offset, err = parsePoint(f[3])
		case len(f) == 5 && f[3] == "from" && validName(f[4]):
			r.kind, r.a = 'r', p.id(f[4])
			r.offset, err = parsePoint(f[2])
		case len(f) == 6 && f[2] == "between" && f[4] == "and" && validName(f[3]) && validName(f[5]):
			r.kind, r.a, r.b = 'm', p.id(f[3]), p.id(f[5])
		default:
			return nil, bad
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		p.rules = append(p.rules, r)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(p.rules) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	return p, nil
}

// resolveDFS evaluates only the dependencies of target. A cycle, missing
// definition or multiple definitions triggers the general linear solver.
func (p *puzzle) resolveDFS(target int) (*point, bool) {
	defs := make([][]rule, len(p.ids))
	for _, r := range p.rules {
		defs[r.name] = append(defs[r.name], r)
	}
	memo := make([]*point, len(p.ids))
	active := make([]bool, len(p.ids))
	two := big.NewRat(2, 1)
	var visit func(int) (*point, bool)
	visit = func(id int) (*point, bool) {
		if memo[id] != nil {
			return memo[id], true
		}
		if active[id] || len(defs[id]) != 1 {
			return nil, false
		}
		active[id] = true
		defer func() { active[id] = false }()
		r := defs[id][0]
		v := new(point)
		switch r.kind {
		case 'a':
			v = r.offset
		case 'r':
			a, ok := visit(r.a)
			if !ok {
				return nil, false
			}
			for i := range v {
				v[i].Add(&a[i], &r.offset[i])
			}
		case 'm':
			a, ok := visit(r.a)
			if !ok {
				return nil, false
			}
			b, ok := visit(r.b)
			if !ok {
				return nil, false
			}
			for i := range v {
				v[i].Add(&a[i], &b[i])
				v[i].Quo(&v[i], two)
			}
		}
		memo[id] = v
		return v, true
	}
	return visit(target)
}

// An equation has sparse coefficients and two right-hand sides, one per axis.
// Zero coefficients are never stored. A basis row is immutable after insertion.
type equation struct {
	coeff map[int]*big.Rat
	rhs   point
}

func (e *equation) add(col int, v *big.Rat) {
	if v.Sign() == 0 {
		return
	}
	if old, ok := e.coeff[col]; ok {
		old.Add(old, v)
		if old.Sign() == 0 {
			delete(e.coeff, col)
		}
	} else {
		e.coeff[col] = new(big.Rat).Set(v)
	}
}

func (e *equation) pivot() int {
	p := -1
	for col := range e.coeff {
		if p < 0 || col < p {
			p = col
		}
	}
	return p
}

func (e *equation) normalize(pivot int) {
	factor := new(big.Rat).Set(e.coeff[pivot])
	for _, v := range e.coeff {
		v.Quo(v, factor)
	}
	for i := range e.rhs {
		e.rhs[i].Quo(&e.rhs[i], factor)
	}
}

// Eliminate a pivot using a normalized basis row.
func (e *equation) eliminate(row *equation, pivot int) {
	factor := new(big.Rat).Neg(e.coeff[pivot])
	var term big.Rat
	for col, v := range row.coeff {
		term.Mul(factor, v)
		e.add(col, &term)
	}
	for i := range e.rhs {
		term.Mul(factor, &row.rhs[i])
		e.rhs[i].Add(&e.rhs[i], &term)
	}
}

func (r rule) equation(order []int) *equation {
	e := &equation{coeff: make(map[int]*big.Rat, 3)}
	one, minusOne := big.NewRat(1, 1), big.NewRat(-1, 1)
	switch r.kind {
	case 'a':
		e.add(order[r.name], one)
	case 'r':
		e.add(order[r.name], one)
		e.add(order[r.a], minusOne)
	case 'm':
		e.add(order[r.name], big.NewRat(2, 1))
		e.add(order[r.a], minusOne)
		e.add(order[r.b], minusOne)
	}
	if r.offset != nil {
		for i := range e.rhs {
			e.rhs[i].Set(&r.offset[i])
		}
	}
	return e
}

type linearSystem struct {
	order []int // original variable ID -> column index
	basis []*equation
}

func (p *puzzle) buildSystem() (*linearSystem, error) {
	n := len(p.ids)
	degree := make([]int, n)
	cols, order := make([]int, n), make([]int, n)
	for i := range cols {
		cols[i] = i
	}
	for _, r := range p.rules {
		degree[r.name]++
		if r.kind != 'a' {
			degree[r.a]++
		}
		if r.kind == 'm' {
			degree[r.b]++
		}
	}
	// Static low-degree-first ordering is a fill-in heuristic, not a guarantee.
	sort.SliceStable(cols, func(i, j int) bool { return degree[cols[i]] < degree[cols[j]] })
	for col, id := range cols {
		order[id] = col
	}
	s := &linearSystem{order: order, basis: make([]*equation, n)}
	// Insert short constraints first to encourage sparse pivots.
	for _, kind := range []byte{'a', 'r', 'm'} {
		for _, r := range p.rules {
			if r.kind != kind {
				continue
			}
			e := r.equation(order)
			for {
				col := e.pivot()
				if col < 0 {
					if e.rhs[0].Sign() != 0 || e.rhs[1].Sign() != 0 {
						return nil, fmt.Errorf("inconsistent location constraints")
					}
					break
				}
				if row := s.basis[col]; row != nil {
					e.eliminate(row, col)
				} else {
					e.normalize(col)
					s.basis[col] = e
					break
				}
			}
		}
	}
	return s, nil
}

// Reduce the unit row for target against the echelon basis. The target is
// uniquely determined iff its unit row belongs to the coefficient row space.
func (s *linearSystem) resolve(target int) (*point, error) {
	e := &equation{coeff: map[int]*big.Rat{s.order[target]: big.NewRat(1, 1)}}
	for col := e.pivot(); col >= 0; col = e.pivot() {
		row := s.basis[col]
		if row == nil {
			return nil, fmt.Errorf("target is not uniquely determined")
		}
		e.eliminate(row, col)
	}
	v := new(point)
	for i := range v {
		v[i].Neg(&e.rhs[i])
	}
	return v, nil
}

func run(r io.Reader, w io.Writer, part int) error {
	p, err := readPuzzle(r)
	if err != nil {
		return err
	}
	var system *linearSystem
	resolve := func(name string, dfs bool) (*point, error) {
		id, ok := p.ids[name]
		if !ok {
			return nil, fmt.Errorf("location %s not found", name)
		}
		if dfs {
			if v, ok := p.resolveDFS(id); ok {
				return v, nil
			}
		}
		if system == nil {
			system, err = p.buildSystem()
			if err != nil {
				return nil, err
			}
		}
		return system.resolve(id)
	}
	if part != 2 {
		v, err := resolve("SHOVEL", true)
		if err != nil {
			return fmt.Errorf("part 1: %w", err)
		}
		fmt.Fprintf(w, "Part 1: %s\n", v)
	}
	if part != 1 {
		v, err := resolve("X", false)
		if err != nil {
			return fmt.Errorf("part 2: %w", err)
		}
		fmt.Fprintf(w, "Part 2: %s\n", v)
	}
	return nil
}

func main() {
	part := flag.Int("part", 0, "0: both parts, 1: SHOVEL, 2: X")
	flag.Parse()
	if *part < 0 || *part > 2 {
		log.Fatal("part must be 0, 1 or 2")
	}
	if err := run(os.Stdin, os.Stdout, *part); err != nil {
		log.Fatal(err)
	}
}