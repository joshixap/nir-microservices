package main

import "sort"

type Candidate struct{ ID, Work, Tail int }
type Machine struct {
	ID, Speed int
	Busy      bool
	WaitMS    float64
}
type Front struct {
	Strategy string
	Ready    []Candidate
	Pool     []Machine
}
type Assignment struct{ Node, Worker int }

// раздаём готовые узлы по приоритету, начиная с самой быстрой машины
func schedule(f Front) []Assignment {
	sort.SliceStable(f.Ready, func(i, j int) bool {
		a, b := f.Ready[i], f.Ready[j]
		switch f.Strategy {
		case "longest":
			return a.Work > b.Work
		case "tail", "adaptive":
			return a.Tail > b.Tail
		default:
			return a.ID < b.ID
		}
	})
	sort.SliceStable(f.Pool, func(i, j int) bool { return f.Pool[i].Speed > f.Pool[j].Speed })
	var plan []Assignment
	for _, m := range f.Pool {
		if m.Busy || len(f.Ready) == 0 {
			continue
		}
		v := f.Ready[0]
		if f.Strategy == "adaptive" && len(f.Ready) < len(f.Pool) {
			// ждём только того, кто уже работает и успеет закончить новый вызов раньше
			for _, other := range f.Pool {
				if other.Busy && other.WaitMS+float64(v.Work)/float64(other.Speed) < float64(v.Work)/float64(m.Speed) {
					return plan
				}
			}
		}
		plan = append(plan, Assignment{v.ID, m.ID})
		f.Ready = f.Ready[1:]
	}
	return plan
}
