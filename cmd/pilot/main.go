// Pilot compares offline list schedules in virtual time.
package main

import (
	"fmt"
	"math/bits"
	"sort"
)

type node struct {
	work    int
	parents []int // indices in topological order
}

type graph []node

type stats struct {
	height, width, work, span int
	tail                      []int
}

func analyze(g graph) stats {
	n := len(g)
	if n == 0 || n > 64 {
		panic("expected 1..64 nodes")
	}
	a := stats{tail: make([]int, n)}
	h := make([]int, n)
	ancestors := make([]uint64, n)
	for i, v := range g {
		if v.work <= 0 {
			panic("nonpositive work")
		}
		a.work += v.work
		h[i] = 1
		for _, j := range v.parents {
			if j < 0 || j >= i {
				panic("expected topological order")
			}
			h[i] = max(h[i], 1+h[j])
			ancestors[i] |= ancestors[j] | 1<<j
		}
		a.height = max(a.height, h[i])
	}
	for i := n - 1; i >= 0; i-- {
		a.tail[i] += g[i].work
		a.span = max(a.span, a.tail[i])
		for _, j := range g[i].parents {
			a.tail[j] = max(a.tail[j], a.tail[i])
		}
	}
	// Dilworth: match comparable pairs, including indirect dependencies.
	match := make([]int, n)
	var seen uint64
	var augment func(int) bool
	augment = func(i int) bool {
		for s := ancestors[i]; s != 0; s &= s - 1 {
			j := bits.TrailingZeros64(s)
			if seen&(1<<j) != 0 {
				continue
			}
			seen |= 1 << j
			if match[j] == 0 || augment(match[j]-1) {
				match[j] = i + 1
				return true
			}
		}
		return false
	}
	for i := range g {
		seen = 0
		if !augment(i) {
			a.width++
		}
	}
	return a
}

// Assign ready nodes to idle machines, fastest first. Process simultaneous finishes together.
func run(g graph, priority []int, speeds []float64) float64 {
	speed := append([]float64(nil), speeds...)
	sort.Sort(sort.Reverse(sort.Float64Slice(speed)))
	free := make([]float64, len(speed))
	finish := make([]float64, len(g))
	now := 0.0
	for left := len(g); left > 0; {
		for k, t := range free {
			if t > now {
				continue
			}
			best := -1
		nextNode:
			for i, v := range g {
				if finish[i] != 0 {
					continue
				}
				for _, j := range v.parents {
					if finish[j] == 0 || finish[j] > now {
						continue nextNode
					}
				}
				if best < 0 || priority[i] > priority[best] {
					best = i
				}
			}
			if best < 0 {
				break
			}
			free[k] = now + float64(g[best].work)/speed[k]
			finish[best] = free[k]
			left--
		}
		next := 0.0
		for _, t := range free {
			if t > now && (next == 0 || t < next) {
				next = t
			}
		}
		if next == 0 {
			panic("no progress")
		}
		now = next
	}
	for _, t := range free {
		now = max(now, t)
	}
	return now
}

func main() {
	fmt.Println("graph,speeds,height,width,work,span,LB,topo,tail,longest")
	for _, example := range []struct {
		name string
		g    graph
	}{
		{"chain", graph{{4, nil}, {4, []int{0}}, {4, []int{1}}, {4, []int{2}}, {4, []int{3}}}},
		{"fork", graph{{2, nil}, {4, []int{0}}, {6, []int{0}}, {3, []int{0}}, {3, []int{3}}, {2, []int{1, 2, 4}}}},
		{"retry", graph{{2, nil}, {4, []int{0}}, {4, []int{0}}, {2, []int{2}}, {4, []int{3}}, {2, []int{4}}, {2, []int{1, 5}}}},
	} {
		g := example.g
		a := analyze(g)
		w := make([]int, len(g))
		for i, v := range g {
			w[i] = v.work
		}
		for _, s := range [][]float64{{1, 1}, {2, 1}} {
			lb := max(float64(a.span)/s[0], float64(a.work)/(s[0]+s[1]))
			fmt.Printf("%s,%g+%g,%d,%d,%d,%d,%.3f,%g,%g,%g\n", example.name, s[0], s[1], a.height, a.width, a.work, a.span, lb, run(g, make([]int, len(g)), s), run(g, a.tail, s), run(g, w, s))
		}
	}
}
