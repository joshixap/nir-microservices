package main

import (
	"testing"

	"github.com/joshixap/nir-microservices/internal/model"
)

func TestWidth(t *testing.T) {
	// без косвенных зависимостей ширина получится равной трём вместо двух
	g := model.Graph{
		{Work: 1},
		{Work: 1},
		{Work: 1, Parents: []int{0, 1}},
		{Work: 1, Parents: []int{2}},
		{Work: 1, Parents: []int{2}}}
	a := model.Analyze(g)
	if a.Width != 2 || a.Height != 3 || a.Span != 3 || a.Work != 5 {
		t.Fatal(a)
	}
	if got := run(g, a.Tail, []float64{1, 1}); got != 3 {
		t.Fatal(got)
	}
}

func TestSlowBranch(t *testing.T) {
	g := model.Graph{
		{Work: 2},
		{Work: 4, Parents: []int{0}},
		{Work: 4, Parents: []int{0}},
		{Work: 2, Parents: []int{2}},
		{Work: 4, Parents: []int{3}},
		{Work: 2, Parents: []int{4}},
		{Work: 2, Parents: []int{1, 5}}}
	a := model.Analyze(g)
	s := []float64{1, 2}
	if a.Span != 16 || a.Width != 2 || run(g, a.Tail, s) != 8 || run(g, make([]int, len(g)), s) != 10 {
		t.Fatal(a)
	}
}
