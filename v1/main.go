package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// main.go — load a config file, start the HTTP server, route each request to the engine.
// Usage: go run . [config-file]   (defaults to sim.yaml; .json files are also supported)

func main() {
	path := "sim.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot read %s: %v", path, err)
	}
	var cfg Config
	if strings.HasSuffix(path, ".json") {
		err = json.Unmarshal(data, &cfg)
	} else {
		err = yaml.Unmarshal(data, &cfg)
	}
	if err != nil {
		log.Fatalf("bad config %s: %v", path, err)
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

	fmt.Printf("Xsync running on http://localhost:8080 (config: %s)\n", path)
	fmt.Println("endpoints:")
	for route := range eng.endpoints {
		fmt.Println("  " + route)
	}
	log.Fatal(http.ListenAndServe(":8080", nil))
}
