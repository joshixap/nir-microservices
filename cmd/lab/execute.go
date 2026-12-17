package main

import (
	"context"
	"fmt"
	"time"

	"github.com/joshixap/nir-microservices/internal/model"
)

type Event struct {
	Node, Worker, Attempt int
	StartMS, EndMS        float64
	Retry                 bool
}
type Result struct {
	Strategy                                       string
	Speeds                                         []int
	Initial, Actual                                model.Stats
	InitialBoundMS, BoundMS, ElapsedMS, Efficiency float64
	Trace                                          []Event
}
type completion struct {
	event Event
	err   error
}
type cluster struct {
	scheduler string
	workers   []string
}

// сохраняем доли миллисекунды для коротких вызовов
func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// запускаем готовые узлы и открываем доступ к потомкам после успешного ответа
func (c cluster) execute(ctx context.Context, t model.Task) (Result, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var out Result
	out.Strategy = t.Strategy
	for i, url := range c.workers {
		var speed int
		if err := post(ctx, url+"/speed", nil, &speed); err != nil {
			return out, err
		}
		if speed < 1 || speed > 100 {
			return out, fmt.Errorf("worker %d: invalid speed", i)
		}
		out.Speeds = append(out.Speeds, speed)
	}
	out.Initial = model.Analyze(t.Nodes)
	out.InitialBoundMS = out.Initial.Bound(out.Speeds)
	out.Actual = model.Analyze(t.Expanded())
	out.BoundMS = out.Actual.Bound(out.Speeds)

	start := time.Now()
	n := len(t.Nodes)
	done, running := make([]bool, n), make([]bool, n)
	attempts := make([]int, n)
	until := make([]time.Time, len(c.workers))
	completed := make(chan completion, len(c.workers))
	active := 0
	for remaining := n; remaining > 0; {
		f := Front{Strategy: t.Strategy}
	ready:
		for i, v := range t.Nodes {
			if done[i] || running[i] {
				continue
			}
			for _, j := range v.Parents {
				if !done[j] {
					continue ready
				}
			}
			f.Ready = append(f.Ready, Candidate{i, v.Work, out.Initial.Tail[i]})
		}
		for i, s := range out.Speeds {
			f.Pool = append(f.Pool, Machine{i, s, !until[i].IsZero(), max(0.0, ms(time.Until(until[i])))})
		}
		if len(f.Ready) > 0 && active < len(c.workers) {
			var plan []Assignment
			if err := post(ctx, c.scheduler+"/schedule", f, &plan); err != nil {
				return out, err
			}
			for _, a := range plan {
				i, k := a.Node, a.Worker
				eligible := false
				for _, v := range f.Ready {
					if v.ID == i {
						eligible = true
					}
				}
				if !eligible || running[i] || k < 0 || k >= len(until) || !until[k].IsZero() {
					return out, fmt.Errorf("invalid assignment")
				}
				running[i] = true
				active++
				attempts[i]++
				work := t.Nodes[i].Work
				until[k] = time.Now().Add(time.Duration(work) * time.Millisecond / time.Duration(out.Speeds[k]))
				e := Event{Node: i, Worker: k, Attempt: attempts[i], StartMS: ms(time.Since(start))}
				go func() {
					var ok bool
					err := post(ctx, c.workers[k]+"/work", work, &ok)
					if err == nil && !ok {
						err = fmt.Errorf("worker rejected task")
					}
					e.EndMS = ms(time.Since(start))
					completed <- completion{e, err}
				}()
			}
		}
		if active == 0 {
			return out, fmt.Errorf("scheduler made no progress")
		}
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case result := <-completed:
			if result.err != nil {
				return out, result.err
			}
			e := result.event
			active--
			until[e.Worker] = time.Time{}
			running[e.Node] = false
			// результат проверки виден исполнителю только после завершения вызова
			e.Retry = e.Attempt <= t.Retries[e.Node]
			if !e.Retry {
				done[e.Node] = true
				remaining--
			}
			out.Trace = append(out.Trace, e)
		}
	}
	out.ElapsedMS = ms(time.Since(start))
	out.Efficiency = out.BoundMS / out.ElapsedMS
	return out, nil
}
