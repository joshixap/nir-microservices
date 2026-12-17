package model

import "math/bits"

type Node struct {
	Work    int
	Parents []int // номера предшественников в порядке обхода
}

type Graph []Node

type Stats struct {
	Height, Width, Work, Span int
	Tail                      []int
}

// считаем высоту, ширину и работу на путях проверенного графа
func Analyze(g Graph) Stats {
	n := len(g)
	if n == 0 || n > 64 {
		panic("expected 1..64 nodes")
	}
	a := Stats{Tail: make([]int, n)}
	h := make([]int, n)
	ancestors := make([]uint64, n)
	for i, v := range g {
		if v.Work <= 0 {
			panic("nonpositive work")
		}
		a.Work += v.Work
		h[i] = 1
		for _, j := range v.Parents {
			if j < 0 || j >= i {
				panic("expected topological order")
			}
			h[i] = max(h[i], 1+h[j])
			ancestors[i] |= ancestors[j] | 1<<j
		}
		a.Height = max(a.Height, h[i])
	}
	for i := n - 1; i >= 0; i-- {
		a.Tail[i] += g[i].Work
		a.Span = max(a.Span, a.Tail[i])
		for _, j := range g[i].Parents {
			a.Tail[j] = max(a.Tail[j], a.Tail[i])
		}
	}
	// учитываем и косвенные зависимости, иначе завысим ширину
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
			a.Width++
		}
	}
	return a
}
