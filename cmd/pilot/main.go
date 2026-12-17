// сравниваем расписания в виртуальном времени
package main

import (
	"fmt"
	"sort"

	"github.com/joshixap/nir-microservices/internal/model"
)

// сначала освобождаем всех, кто закончил одновременно, затем раздаём работу
func run(g model.Graph, priority []int, speeds []float64) float64 {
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
				for _, j := range v.Parents {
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
			free[k] = now + float64(g[best].Work)/speed[k]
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
		g    model.Graph
	}{
		{"chain", model.Graph{
			{Work: 4},
			{Work: 4, Parents: []int{0}},
			{Work: 4, Parents: []int{1}},
			{Work: 4, Parents: []int{2}},
			{Work: 4, Parents: []int{3}},
		}},
		{"fork", model.Graph{
			{Work: 2},
			{Work: 4, Parents: []int{0}},
			{Work: 6, Parents: []int{0}},
			{Work: 3, Parents: []int{0}},
			{Work: 3, Parents: []int{3}},
			{Work: 2, Parents: []int{1, 2, 4}},
		}},
		{"retry", model.Graph{
			{Work: 2},
			{Work: 4, Parents: []int{0}},
			{Work: 4, Parents: []int{0}},
			{Work: 2, Parents: []int{2}},
			{Work: 4, Parents: []int{3}},
			{Work: 2, Parents: []int{4}},
			{Work: 2, Parents: []int{1, 5}},
		}},
	} {
		g := example.g
		a := model.Analyze(g)
		w := make([]int, len(g))
		for i, v := range g {
			w[i] = v.Work
		}
		for _, s := range [][]float64{{1, 1}, {2, 1}} {
			lb := max(float64(a.Span)/s[0], float64(a.Work)/(s[0]+s[1]))
			fmt.Printf("%s,%g+%g,%d,%d,%d,%d,%.3f,%g,%g,%g\n", example.name, s[0], s[1], a.Height, a.Width, a.Work, a.Span, lb, run(g, make([]int, len(g)), s), run(g, a.Tail, s), run(g, w, s))
		}
	}
}
