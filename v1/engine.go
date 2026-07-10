package main

import (
	"fmt"
	"log"

	"github.com/expr-lang/expr"
)

// engine.go — THE L1 RUNNER.
// It reads the config and, for each request, walks an endpoint's steps in order:
//   when <condition>  ->  do <operations>  ->  respond <status/body>
// All the logic (the numbers, the if/then) lives in the config, not here.

// ---- config shapes (parsed from sim.yaml) ----

type Config struct {
	Capsules  map[string]string `yaml:"capsules"`  // name -> kind
	Seed      []DoStep          `yaml:"seed"`      // initial data
	Endpoints map[string][]Step `yaml:"endpoints"` // "POST /login" -> steps
}

type Step struct {
	When    string   `yaml:"when"`    // condition; skip step if false
	Do      []DoStep `yaml:"do"`      // operations to run
	Respond *Respond `yaml:"respond"` // if set, send this and stop
}

type DoStep struct {
	Set  string `yaml:"set"`  // optional: store result in this ctx var
	Expr string `yaml:"expr"` // expression to evaluate
}

type Respond struct {
	Status int            `yaml:"status"`
	Body   map[string]any `yaml:"body"` // string values starting with "=" are evaluated
}

// ---- engine ----

type Engine struct {
	caps      map[string]any
	clock     *Clock
	endpoints map[string][]Step
}

func NewEngine(cfg Config) *Engine {
	e := &Engine{caps: map[string]any{}, endpoints: cfg.Endpoints}
	for name, kind := range cfg.Capsules {
		c := NewCapsule(kind)
		e.caps[name] = c
		if cl, ok := c.(*Clock); ok {
			e.clock = cl
		}
	}
	for _, d := range cfg.Seed {
		if _, err := e.eval(d.Expr, map[string]any{}); err != nil {
			log.Fatalf("seed error in %q: %v", d.Expr, err)
		}
	}
	return e
}

// eval runs one expression with the capsules, `now`, and the request ctx in scope.
func (e *Engine) eval(code string, ctx map[string]any) (any, error) {
	env := map[string]any{}
	for k, v := range e.caps {
		env[k] = v
	}
	if e.clock != nil {
		env["now"] = e.clock.Now()
	} else {
		env["now"] = int64(0)
	}
	env["str"] = func(v any) string { return fmt.Sprint(v) }
	env["num"] = func(v any) int64 { // JSON numbers arrive as float64; coerce to int64
		switch n := v.(type) {
		case float64:
			return int64(n)
		case int64:
			return n
		case int:
			return int64(n)
		}
		return 0
	}
	env["int"] = func(v any) int { // same, but for capsule ops that take a plain int (e.g. Latency.Delay)
		switch n := v.(type) {
		case float64:
			return int(n)
		case int64:
			return int(n)
		case int:
			return n
		}
		return 0
	}
	for k, v := range ctx {
		env[k] = v
	}
	return expr.Eval(code, env)
}

// handle runs an endpoint's steps for one request.
func (e *Engine) handle(route string, req map[string]any) (int, map[string]any) {
	steps, ok := e.endpoints[route]
	if !ok {
		return 404, map[string]any{"error": "no such endpoint: " + route}
	}
	ctx := map[string]any{}
	for k, v := range req {
		ctx[k] = v
	}
	for _, step := range steps {
		if step.When != "" {
			v, err := e.eval(step.When, ctx)
			if err != nil {
				return 500, map[string]any{"error": err.Error()}
			}
			if b, _ := v.(bool); !b {
				continue
			}
		}
		for _, d := range step.Do {
			v, err := e.eval(d.Expr, ctx)
			if err != nil {
				return 500, map[string]any{"error": err.Error()}
			}
			if d.Set != "" {
				ctx[d.Set] = v
			}
		}
		if step.Respond != nil {
			return step.Respond.Status, e.render(step.Respond.Body, ctx)
		}
	}
	return 500, map[string]any{"error": "no step matched"}
}

// render builds the response body; values like "=expr" are evaluated.
func (e *Engine) render(body map[string]any, ctx map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range body {
		if s, ok := v.(string); ok && len(s) > 0 && s[0] == '=' {
			r, err := e.eval(s[1:], ctx)
			if err != nil {
				out[k] = "ERR: " + err.Error()
			} else {
				out[k] = r
			}
		} else {
			out[k] = v
		}
	}
	return out
}
