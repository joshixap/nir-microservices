package main

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/joshixap/nir-microservices/internal/model"
)

func TestBarrier(t *testing.T) {
	a, b, s := httptest.NewServer(worker(2)), httptest.NewServer(worker(1)), httptest.NewServer(scheduler())
	defer a.Close()
	defer b.Close()
	defer s.Close()
	server := httptest.NewServer(api(cluster{s.URL, []string{a.URL, b.URL}}))
	defer server.Close()
	task := model.Task{Nodes: model.Graph{{Work: 10}, {Work: 15}, {Work: 2, Parents: []int{0, 1}}}, Retries: map[int]int{1: 1}}
	for _, mode := range []string{"topo", "tail", "longest", "adaptive"} {
		task.Strategy = mode
		var r Result
		if err := post(context.Background(), server.URL+"/run", task, &r); err != nil {
			t.Fatal(err)
		}
		if len(r.Trace) != 4 || r.Actual.Work != 42 || r.Initial.Work != 27 || r.BoundMS != 16 || r.InitialBoundMS != 9 || r.Efficiency > 1 {
			t.Fatal(r)
		}
		finished := map[int]float64{}
		for _, e := range r.Trace {
			if e.Retry != (e.Node == 1 && e.Attempt == 1) {
				t.Fatal(e)
			}
			if e.Node == 2 && (len(finished) != 2 || e.StartMS < max(finished[0], finished[1])) {
				t.Fatal(r.Trace)
			}
			if !e.Retry {
				finished[e.Node] = e.EndMS
			}
		}
	}
}

func TestAdaptive(t *testing.T) {
	f := Front{"adaptive", []Candidate{{0, 100, 100}}, []Machine{{0, 2, true, 10}, {1, 1, false, 0}}}
	if len(schedule(f)) != 0 {
		t.Fatal("expected wait")
	}
	f.Pool[0].WaitMS = 60
	if len(schedule(f)) != 1 {
		t.Fatal("expected immediate start")
	}
}

func TestInvalidTask(t *testing.T) {
	for _, task := range []model.Task{
		{Strategy: "tail", Nodes: model.Graph{{Work: 1, Parents: []int{0}}}},
		{Strategy: "tail", Nodes: model.Graph{{Work: 1}}, Retries: map[int]int{0: 64}},
		{Strategy: "other", Nodes: model.Graph{{Work: 1}}},
	} {
		if task.Validate() == nil {
			t.Fatal(task)
		}
	}
}
