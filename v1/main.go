package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"gopkg.in/yaml.v3"
)

// main.go — load sim.yaml, start the HTTP server, route each request to the engine.

func main() {
	data, err := os.ReadFile("sim.yaml")
	if err != nil {
		log.Fatalf("cannot read sim.yaml: %v", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("bad sim.yaml: %v", err)
	}
	eng := NewEngine(cfg)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + r.URL.Path

		// build the request map: query params + JSON body
		req := map[string]any{}
		for k, vs := range r.URL.Query() {
			if len(vs) > 0 {
				req[k] = vs[0]
			}
		}
		if b, _ := io.ReadAll(r.Body); len(b) > 0 {
			var body map[string]any
			if json.Unmarshal(b, &body) == nil {
				for k, v := range body {
					req[k] = v
				}
			}
		}

		status, body := eng.handle(route, req)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(body)
		log.Printf("%s -> %d", route, status)
	})

	fmt.Println("Xsync running on http://localhost:8080")
	fmt.Println("endpoints:")
	for route := range eng.endpoints {
		fmt.Println("  " + route)
	}
	log.Fatal(http.ListenAndServe(":8080", nil))
}
