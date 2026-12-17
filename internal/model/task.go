package model

import "fmt"

type Task struct {
	Nodes    Graph
	Retries  map[int]int
	Strategy string
}

// проверяем номера зависимостей и считаем, сколько запусков потребуется с повторами
func (t Task) Validate() error {
	n := len(t.Nodes)
	if n < 1 || n > 64 {
		return fmt.Errorf("нужно от 1 до 64 узлов")
	}
	for i, v := range t.Nodes {
		if v.Work < 1 || v.Work > 1000 {
			return fmt.Errorf("узел %d: работа вне диапазона 1..1000", i)
		}
		seen := map[int]bool{}
		for _, j := range v.Parents {
			if j < 0 || j >= i || seen[j] {
				return fmt.Errorf("узел %d: неверная зависимость %d", i, j)
			}
			seen[j] = true
		}
	}
	for id, count := range t.Retries {
		if id < 0 || id >= len(t.Nodes) || count < 0 || count > 64-n {
			return fmt.Errorf("недопустимый повтор узла %d или больше 64 запусков", id)
		}
		n += count
	}
	switch t.Strategy {
	case "topo", "tail", "longest", "adaptive":
		return nil
	}
	return fmt.Errorf("неизвестная стратегия %q", t.Strategy)
}

// потомки ждут последнюю успешную попытку каждого предшественника
func (t Task) Expanded() Graph {
	var g Graph
	last := make([]int, len(t.Nodes))
	for i, v := range t.Nodes {
		var parents []int
		for _, j := range v.Parents {
			parents = append(parents, last[j])
		}
		for k := 0; k <= t.Retries[i]; k++ {
			last[i] = len(g)
			g = append(g, Node{v.Work, parents})
			parents = []int{last[i]}
		}
	}
	return g
}

// берём более строгую из двух границ по зависимостям и по суммарной скорости
func (a Stats) Bound(speeds []int) float64 {
	total, fast := 0, 0
	for _, s := range speeds {
		total += s
		fast = max(fast, s)
	}
	return max(float64(a.Work)/float64(total), float64(a.Span)/float64(fast))
}
