package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joshixap/nir-microservices/internal/model"
)

// все ветви начинаются после подготовки и сходятся перед сборкой
func generate(width, depth, work, retries int) model.Task {
	t := model.Task{Strategy: "tail", Nodes: model.Graph{{Work: work}}, Retries: map[int]int{}}
	ends := []int{}
	for branch := 0; branch < width; branch++ {
		parent := 0
		for step := 0; step < depth; step++ {
			t.Nodes = append(t.Nodes, model.Node{Work: work, Parents: []int{parent}})
			parent = len(t.Nodes) - 1
		}
		ends = append(ends, parent)
	}
	t.Nodes = append(t.Nodes, model.Node{Work: work, Parents: ends})
	if retries > 0 {
		t.Retries[ends[len(ends)-1]] = retries
	}
	return t
}

// печатаем строку измерений только после успешного завершения графа
func measure(client *http.Client, url string, t model.Task, round int) error {
	data, err := json.Marshal(t)
	if err != nil {
		return err
	}
	res, err := client.Post(url+"/run", "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s: %s", t.Strategy, res.Status)
	}
	var v struct {
		ElapsedMS, BoundMS, Efficiency float64
		Actual                         model.Stats
		Speeds                         []int
	}
	if err = json.NewDecoder(res.Body).Decode(&v); err != nil {
		return err
	}
	fmt.Printf("%d,%s,%v,%d,%d,%d,%.3f,%.3f,%.5f\n", round, t.Strategy, v.Speeds, v.Actual.Height, v.Actual.Width, v.Actual.Work, v.BoundMS, v.ElapsedMS, v.Efficiency)
	return nil
}

func main() {
	width := flag.Int("width", 3, "branches")
	depth := flag.Int("depth", 2, "steps per branch")
	work := flag.Int("work", 40, "work per node")
	retries := flag.Int("retries", 1, "extra attempts on the last branch")
	runs := flag.Int("runs", 0, "rounds per strategy, zero prints JSON")
	url := flag.String("url", "http://127.0.0.1:18080", "API address")
	input := flag.String("input", "", "task JSON file")
	flag.Parse()
	var t model.Task
	if *input != "" {
		file, err := os.Open(*input)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		d := json.NewDecoder(file)
		d.DisallowUnknownFields()
		if err = d.Decode(&t); err != nil {
			log.Fatal(err)
		}
	} else {
		if *width < 1 || *depth < 1 || *width > 62 / *depth {
			log.Fatal("invalid dimensions")
		}
		t = generate(*width, *depth, *work, *retries)
	}
	if err := t.Validate(); err != nil {
		log.Fatal(err)
	}
	if *runs < 0 || *retries < 0 {
		log.Fatal("negative count")
	}
	if *runs == 0 {
		json.NewEncoder(os.Stdout).Encode(t)
		return
	}
	client := &http.Client{Timeout: 95 * time.Second}
	modes := []string{"topo", "tail", "longest", "adaptive"}
	fmt.Println("round,strategy,speeds,height,width,work,bound_ms,elapsed_ms,efficiency")
	for r := 0; r < *runs; r++ {
		for j := range modes {
			t.Strategy = modes[(r+j)%len(modes)]
			if err := measure(client, *url, t, r+1); err != nil {
				log.Fatal(err)
			}
		}
	}
}
