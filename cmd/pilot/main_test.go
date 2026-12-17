package main

import "testing"

func TestWidth(t *testing.T) {
	// Two inputs, one barrier, two outputs. Only matching on the closure gives 2.
	g := graph{{1, nil}, {1, nil}, {1, []int{0, 1}}, {1, []int{2}}, {1, []int{2}}}
	a := analyze(g)
	if a.width != 2 || a.height != 3 || a.span != 3 || a.work != 5 {
		t.Fatal(a)
	}
	if got := run(g, a.tail, []float64{1, 1}); got != 3 {
		t.Fatal(got)
	}
}

func TestSlowBranch(t *testing.T) {
	g := graph{{2, nil}, {4, []int{0}}, {4, []int{0}}, {2, []int{2}}, {4, []int{3}}, {2, []int{4}}, {2, []int{1, 5}}}
	a := analyze(g)
	s := []float64{1, 2}
	if a.span != 16 || a.width != 2 || run(g, a.tail, s) != 8 || run(g, make([]int, len(g)), s) != 10 {
		t.Fatal(a)
	}
}
