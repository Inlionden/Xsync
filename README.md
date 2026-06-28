```
██╗  ██╗███████╗██╗   ██╗███╗   ██╗ ██████╗
╚██╗██╔╝██╔════╝╚██╗ ██╔╝████╗  ██║██╔════╝
 ╚███╔╝ ███████╗ ╚████╔╝ ██╔██╗ ██║██║
 ██╔██╗ ╚════██║  ╚██╔╝  ██║╚██╗██║██║
██╔╝ ██╗███████║   ██║   ██║ ╚████║╚██████╗
╚═╝  ╚═╝╚══════╝   ╚═╝   ╚═╝  ╚═══╝ ╚═════╝
        A programmable fake backend for testing
```

**A programmable mock API server with customisable state, rules, and memory control among its capabilities — defined in YAML. Built for testing apps, pipelines, and AI agentic orchestration.**

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)
![Status](https://img.shields.io/badge/status-v1-blue)
![Config](https://img.shields.io/badge/config-YAML%20%7C%20JSON-orange)

Xsync is **not a static mock**. It is a small running backend that *remembers* state across requests, applies *rule-based* logic, and lets you *control simulated time* — all defined in a single YAML file, with no code. Point any HTTP client (Python, Go, JS, curl, or an AI agent) at it and it behaves like a real service.

---

## What it does

- **Stateful** — `POST` creates, `GET` returns it later, counters and lockouts persist across requests. Not canned JSON.
- **Rule-driven** — endpoints run logic (`if wrong password 3 times → lock the account`), defined declaratively in YAML.
- **Time control** — fast-forward simulated time instantly to test expiry, subscriptions, and timeouts without waiting.
- **Config-only** — change behavior by editing `sim.yaml`. No recompiling, no code.
- **Language-agnostic** — it's plain HTTP + JSON, so any language or agent framework uses it with zero special integration.
- **Built for AI agents** — a safe, controllable "world" to test agents and multi-agent orchestration against, instead of production APIs.

---

## How it works (30 seconds)

```
 Your code / AI agent
  (Python · Go · JS · curl · LangChain · any HTTP client)
       │   GET / POST   (plain HTTP + JSON)
       ▼
  ┌────────────────────────────────────────────────┐
  │  Xsync   (one Go binary, runs locally)          │
  │  ────────────────────────────────────────────   │
  │  HTTP router  →  L1 Engine  →  Capsules          │
  │                  (when → do → respond)           │
  │                    ├─ Clock    (time control)    │
  │                    ├─ Store    (memory / state)  │
  │                    └─ Counter  (counters)        │
  │                                                  │
  │  behavior defined entirely in sim.yaml           │
  └────────────────────────────────────────────────┘
       │   stateful, rule-driven JSON response
       ▼
  a realistic fake backend — no real infra, no cost
```

- **Capsule** — the core atom: a small unit of *state + operations* (`Clock`, `Store`, `Counter`). Everything is built from these.
- **L1 Engine** — for each request, walks an endpoint's steps: `when <condition> → do <operations> → respond <status/body>`.
- **sim.yaml** — your config. It declares the capsules and the endpoint logic. This is the whole "brain."

---

## Get started (60 seconds)

```bash
# 1 — clone
git clone https://github.com/Inlionden/Xsync.git
cd Xsync/v1

# 2 — run  (requires Go 1.21+)
go run .                       # starts the auth demo on http://localhost:8080
go run . examples/todo.yaml    # or run a different "world"
```

Then talk to it like a real API:

```bash
# log in -> get a token
curl -X POST localhost:8080/login -d '{"user":"alice","password":"pw123"}'
# {"token":"tok-alice-0"}

# use the token
curl "localhost:8080/me?token=tok-alice-0"
# {"user":"alice"}

# time travel: jump 31 simulated minutes ahead, instantly
curl -X POST localhost:8080/_clock/advance -d '{"seconds":1860}'
curl "localhost:8080/me?token=tok-alice-0"
# {"error":"expired"}
```

> **Note (Windows PowerShell):** PowerShell 5.1 mangles inline JSON quotes. Save the body to a file and use `curl -d @body.json`, or use the Python client below.

---

## Use it from any language

No SDK, no import — just HTTP. Example in Python (`pip install -r requirements.txt`):

```python
import requests
BASE = "http://localhost:8080"

r = requests.post(f"{BASE}/login", json={"user": "alice", "password": "pw123"})
token = r.json()["token"]

print(requests.get(f"{BASE}/me", params={"token": token}).json())   # {'user': 'alice'}
```

See [`v1/demo_before_after.py`](v1/demo_before_after.py) for a full before/after demonstration of the problems Xsync solves.

---

## Define your own API (no code)

Behavior lives in `sim.yaml`. An endpoint is a list of steps:

```yaml
capsules:
  ids:   Counter
  todos: Store

endpoints:
  "POST /todos":
    - do:
        - set: id
          expr: "ids.Incr('todo')"
        - expr: "todos.Set(str(id), {id: id, title: title, done: false})"
      respond:
        status: 201
        body: { id: "=id", title: "=title" }
```

Change a number, add an endpoint, swap the logic — restart, done. No Go code touched.

---

## Why

Testing code that depends on external APIs is hard:

- real APIs **cost money** and have **side effects** (real charges, real emails),
- they're **slow and flaky**, making tests slow and non-deterministic,
- you **can't reproduce edge cases on demand** (how do you test "after 30 days" today?),
- and AI agents need a **safe world** to act in — not production.

Xsync gives you a fast, free, controllable fake backend that is realistic enough (state, time, rules) that test results actually mean something.

---

## Project layout

```
Xsync/
├── README.md
├── LICENSE
├── summary.txt          # the long-term vision (25 capabilities)
└── v1/                  # v1 — self-contained codebase
    ├── go.mod  go.sum   # Go dependencies
    ├── main.go          # HTTP server + config loading
    ├── engine.go        # the L1 engine (when → do → respond)
    ├── capsule.go       # the atoms: Clock, Store, Counter
    ├── sim.yaml         # default config (auth demo)
    ├── requirements.txt # Python deps for the demo client
    ├── demo_before_after.py
    └── examples/
        └── todo.yaml    # a second world: stateful CRUD
```

---

## Roadmap

V1 ships the core engine and three capsules (state, rules, time control). The vision (see [`summary.txt`](summary.txt)) is a *synthetic enterprise simulator* — every future capability is "just another capsule" on the same engine:

- failure injection, latency simulation, rate limiting (agent-robustness testing)
- workflows, event bus, webhooks (multi-service orchestration)
- OAuth, security sandbox (expired/revoked tokens)
- industry templates (bank, hospital, e-commerce), synthetic data generation
- observability (logs, traces, metrics), scenario replay

---

## License

MIT — see [LICENSE](LICENSE).
```

