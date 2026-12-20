# kugate

A lightweight, self-hosted traffic control and resilience gateway for APIs and AI agents.

> **Status:** Lab 01, a loopback learning starter. Planned work is in [docs/PROJECT_PLAN.md](docs/PROJECT_PLAN.md).

## Lab 01

Explore outbound HTTP traffic shaping with Go 1.22+ and the standard library.
This loopback demo forwards to a temporary local echo server. Use synthetic data only.

### Run in PowerShell

```powershell
go test -v -count=1 ./...
go run .
```

In another terminal run the following.

```powershell
curl.exe "http://127.0.0.1:8080/jobs?id=7"
curl.exe http://127.0.0.1:8080/healthz
```

The echo should include `"via":"local"`. The health check returns `ok` directly.
Press Ctrl+C to stop the demo.

### Exercise

Read `gateway` in `main.go`. It calls `pace` once when wiring up the handler.
The returned function runs once per request. Edit `pace.go` to share a single
`time.NewTicker(200 * time.Millisecond)` across all callers. Use `select` to
wait on `ticker.C` or `r.Context().Done()`. Return on cancellation.

```powershell
$env:CHECK_PACE = "1"
go test -run TestBurst -v -count=1 -timeout 10s
Remove-Item Env:CHECK_PACE
```

The optional check fails on the starter. Aim for 10 dispatches over roughly
two seconds. A separate sleep per request lets the burst through together.
The check detects early dispatch in this sample. It does not prove smooth
spacing or fairness. `TestBurst` isolates middleware, `TestForward` exercises HTTP.

Next experiment: cancel a waiting request and verify that it never reaches
the next handler. Before deployment add bounded waiting, shutdown and ticker
cleanup, overload handling and real upstream configuration.
