"""
demo_before_after.py

Demonstrates, with real running code, the exact problems Xsync solves.

For each problem:
  BEFORE = how you'd have to fake/test it WITHOUT Xsync (in plain Python)
  AFTER  = the same test against the running Xsync server (http://localhost:8080)

Run:  go run .          (in another terminal, from this same folder)
      python demo_before_after.py
"""
import time
import requests

BASE = "http://localhost:8080"


# ======================================================================
# PROBLEM 1 — testing time-based logic (token expiry after 30 minutes)
# ======================================================================
def before_time_problem():
    """
    Without Xsync: to test "token expires after 30 min" for REAL,
    you must literally wait 30 minutes, OR hand-write a fake clock
    and monkeypatch every place your code calls time.time(). Both
    are slow / fragile. Here we PROVE the wait is real:
    """
    issued_at = time.time()
    ttl = 2  # using 2 seconds instead of 30 min, just so this demo finishes
    print("BEFORE: token issued. To see it expire we must actually wait...")
    time.sleep(ttl + 0.5)                      # <-- this is the pain: REAL waiting
    expired = (time.time() - issued_at) > ttl
    print(f"BEFORE: after sleeping {ttl+0.5}s, expired = {expired}")
    print("        (imagine this is 30 real minutes, not 2 seconds)")


def after_time_problem():
    """
    With Xsync: time is simulated. We jump 31 minutes forward
    INSTANTLY by calling the clock capsule. No waiting at all.
    """
    r = requests.post(f"{BASE}/login", json={"user": "alice", "password": "pw123"})
    token = r.json()["token"]
    print("AFTER:  token issued:", r.json())

    r = requests.get(f"{BASE}/me", params={"token": token})
    print("AFTER:  immediately, /me ->", r.status_code, r.json())

    requests.post(f"{BASE}/_clock/advance", json={"seconds": 1860})  # +31 min, instantly
    r = requests.get(f"{BASE}/me", params={"token": token})
    print("AFTER:  after jumping +31 simulated minutes (0 real seconds) ->",
          r.status_code, r.json())


# ======================================================================
# PROBLEM 2 — static mocks have no memory (can't simulate lockout)
# ======================================================================
def before_memory_problem():
    """
    A typical 'dumb' mock just returns the same fixed response every
    time, no matter how many requests you send. It CANNOT express
    "lock the account after 3 wrong attempts" because it remembers
    nothing between calls.
    """
    def dumb_mock_login(password):
        return (401, {"error": "bad creds"}) if password != "x" else (200, {"ok": True})

    print("BEFORE: a static mock — same response every time, no memory:")
    for i in range(4):
        print(f"   attempt {i+1}:", dumb_mock_login("WRONG"))
    print("   (4th attempt is STILL just 401 — it never locks, because it has no state)")


def after_memory_problem():
    """
    Xsync's Counter + Store capsules give it real memory across
    requests, so it CAN lock the account after 3 failures.
    """
    print("AFTER:  same wrong password sent repeatedly against Xsync:")
    for i in range(3):
        r = requests.post(f"{BASE}/login", json={"user": "bob", "password": "WRONG"})
        print(f"   attempt {i+1}:", r.status_code, r.json())
    r = requests.post(f"{BASE}/login", json={"user": "bob", "password": "x"})  # correct now
    print("   attempt 4 (CORRECT password):", r.status_code, r.json(),
          " <-- locked anyway, because Xsync remembered the failures")


# ======================================================================
# PROBLEM 3 — changing business rules normally means editing code
# ======================================================================
def before_rule_change_problem():
    """
    In a hand-written mock/service, 'lock after 3 fails' is a number
    buried in source code. Changing it to 5 means editing Python,
    redeploying, maybe breaking other tests that import this function.
    """
    MAX_FAILS = 3  # <-- to change behavior, you edit THIS source file
    print(f"BEFORE: max_fails = {MAX_FAILS} is hardcoded in this .py file.")
    print("        Changing the policy means editing code and redeploying.")


def after_rule_change_problem():
    """
    In Xsync, that same number lives in sim.yaml as plain config.
    Open sim.yaml, change `>= 3` to `>= 5`, restart the server.
    No Go code is touched. (We just print where to look — the actual
    edit was demonstrated earlier in the tutorial.)
    """
    print("AFTER:  the same number lives in sim.yaml:")
    print('        - expr: "fails.Incr(user) >= 3 ? locked.Set(user, now + 900) : nil"')
    print("        Change 3 -> 5 in that YAML file, restart, done. No code edited.")


# ======================================================================
if __name__ == "__main__":
    print("\n========== PROBLEM 1: time-based testing ==========")
    before_time_problem()
    print()
    after_time_problem()

    print("\n========== PROBLEM 2: stateless mocks can't lock accounts ==========")
    before_memory_problem()
    print()
    after_memory_problem()

    print("\n========== PROBLEM 3: changing business rules ==========")
    before_rule_change_problem()
    print()
    after_rule_change_problem()
