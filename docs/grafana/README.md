# Grafana dashboard — Adamaton audit-monitor

`audit-monitor.json` is a Grafana 10.x dashboard that surfaces every
metric currently exposed by the `audit-monitor` daemon
(`cmd/audit-monitor`, backed by `p2p/eth/auditmonitor.Monitor`). It is
the operator's at-a-glance view for the alarms documented in
`docs/RUNBOOK-AUDIT.md`: stale outcomes, challenge bursts, and the
v1.0-expected zero on finalized-challenged. The JSON is the inner
dashboard model (no `{"dashboard": ..., "overwrite": ...}` wrapper) so it
imports cleanly via Grafana's "Import via panel JSON" path and via
Grizzly.

## Import paths

**Grafana UI.** Dashboards → New → Import → "Upload JSON file" → pick
`docs/grafana/audit-monitor.json`. On the confirm screen, select the
Prometheus datasource you want bound to `$datasource` and click Import.
Re-running Import on the same file is idempotent because the UID
(`adamaton-audit-monitor-v10`) is stable.

**Grizzly.** From the repo root:

```
grr apply -f docs/grafana/audit-monitor.json
```

Grizzly reads the same UID and updates in place. If your Grizzly
environment is configured for an entire folder, `grr apply -f
docs/grafana/` works too.

## Datasource binding

The dashboard declares one templating variable, `$datasource`, typed
`datasource: prometheus`. The picker is visible at the top of the
dashboard; choose the Prometheus instance that scrapes the audit-monitor
daemon's `/metrics` endpoint (by default `127.0.0.1:9275/metrics` — see
`cmd/audit-monitor/main.go`'s `defaultHTTPAddr`). Every panel reads from
`${datasource}` so once that picker is set the panels light up.

The Prometheus scrape job must reach `audit-monitor /metrics` and emit
the standard `adamaton_audit_*` series unmodified. Relabeling that
renames the `pass` label or drops `adamaton_audit_outcomes_total` will
silently break the by-label panels — keep the metric and label names
intact at scrape time.

The second variable, `$daemon_url`, is a free-text input (default
`http://127.0.0.1:9275`) feeding the operator quicklinks panel.
Override it from the dashboard header when the daemon is behind a
tunnel or a reverse proxy.

## Future work

- Histogram of outcome `similarity_bps`: not exposed as a Prometheus
  metric in `monitor.go` (lives only in the `/outcomes` JSON), skipped.
- Per-worker breakdown: same reason — worker address is on the
  `Outcome` struct but not a Prometheus label.
- RPC reachability gauge: `HealthCheck` toggles a private flag but
  doesn't publish it as a Prometheus metric, so the dashboard links
  to `/health` instead.
