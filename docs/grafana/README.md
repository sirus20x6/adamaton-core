# Grafana dashboards — Adamaton observability

This directory holds the Grafana 10.x dashboards for the Adamaton v1.0
observability daemons. Each dashboard is the inner dashboard model
(no `{"dashboard": ..., "overwrite": ...}` wrapper) so it imports
cleanly via Grafana's "Import via panel JSON" path and via Grizzly.

| File | Daemon | Runbook |
| --- | --- | --- |
| `audit-monitor.json` | `cmd/audit-monitor` (`p2p/eth/auditmonitor.Monitor`) | [`../RUNBOOK-AUDIT.md`](../RUNBOOK-AUDIT.md) |
| `federation-monitor.json` | `cmd/federation-monitor` (`p2p/eth/federationmonitor.Monitor`) | [`../RUNBOOK-FEDERATION.md`](../RUNBOOK-FEDERATION.md) |

## audit-monitor.json

`audit-monitor.json` is a Grafana 10.x dashboard that surfaces every
metric currently exposed by the `audit-monitor` daemon
(`cmd/audit-monitor`, backed by `p2p/eth/auditmonitor.Monitor`). It is
the operator's at-a-glance view for the alarms documented in
`docs/RUNBOOK-AUDIT.md`: stale outcomes, challenge bursts, and the
v1.0-expected zero on finalized-challenged.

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

## federation-monitor.json

`federation-monitor.json` is the companion dashboard for the
`federation-monitor` daemon (`cmd/federation-monitor`, backed by
`p2p/eth/federationmonitor.Monitor`). It surfaces every metric
exposed by the federation subsystem and is the operator's at-a-glance
view for the alarms documented in `docs/RUNBOOK-FEDERATION.md`: stale
federation events, identity burns, credit storms, the audit→federation
rep-bridge break, and pool exodus.

Panel layout (top to bottom):

1. **Top row (4 stat panels).** Seconds since last federation event
   (red at >=1800s), cumulative identity-burns total, reputation
   updates per minute (5m rate ×60), pool leaves per hour (1h rate
   ×3600).
2. **Row 2.** Credit flow — `rate(adamaton_federation_credit_extended_wei_total[5m])`
   on the left, `rate(adamaton_federation_credit_repaid_wei_total[5m])`
   on the right. Unit is the Grafana `short` series because Grafana
   lacks a native wei unit; the legend label notes "wei/s" and the
   panel description points at the 1 ETH = 1e18 wei conversion.
3. **Row 3.** Reputation activity —
   `rate(adamaton_federation_reputation_updates_total[5m])`. A flat
   zero here while the audit-monitor is firing OutcomePosted trips
   the rep-bridge alarm.
4. **Row 4.** Pool churn — joins and leaves overlaid on the same
   panel via two queries (green joins, red leaves). Cross-referenced
   to the pool-exodus alarm in the runbook.
5. **Row 5.** Cumulative donations credited (counter, displayed as
   `short`; divide by 1e18 for ETH).
6. **Bottom row.** Markdown panel with quicklinks to `/credit_lines`,
   `/credit_policies`, `/reputations`, `/pools`, `/health`, `/metrics`,
   and the runbook.

### Import

**Grafana UI.** Dashboards → New → Import → "Upload JSON file" → pick
`docs/grafana/federation-monitor.json`. On the confirm screen, select
the Prometheus datasource for `$datasource` and click Import. Re-running
Import is idempotent because the UID (`adamaton-federation-monitor-v10`)
is stable.

**Grizzly.** From the repo root:

```
grr apply -f docs/grafana/federation-monitor.json
```

### Datasource binding

Like the audit dashboard, this dashboard declares `$datasource` (typed
`datasource: prometheus`) and a free-text `$daemon_url` variable
(default `http://localhost:9276`, the federation-monitor's default
listen addr). Bind `$datasource` to the Prometheus instance that
scrapes the federation-monitor's `/metrics` endpoint, and override
`$daemon_url` if the daemon sits behind a tunnel or reverse proxy.

The Prometheus scrape job must reach `federation-monitor /metrics` and
emit the standard `adamaton_federation_*` series unmodified.
Relabeling that drops any of the nine series (in particular
`adamaton_federation_seconds_since_last_event`, which `absent()` keys
on) will silently degrade the dashboard and break the
`FederationMonitorDegraded` alert.

## Future work

- Histogram of outcome `similarity_bps`: not exposed as a Prometheus
  metric in `monitor.go` (lives only in the `/outcomes` JSON), skipped.
- Per-worker breakdown: same reason — worker address is on the
  `Outcome` struct but not a Prometheus label.
- RPC reachability gauge: `HealthCheck` toggles a private flag but
  doesn't publish it as a Prometheus metric, so the dashboard links
  to `/health` instead.
- Per-pool/per-creditor breakdowns on the federation dashboard: the
  federation monitor exposes per-address state via `/credit_lines`,
  `/credit_policies`, `/reputations`, and `/pools`, but the
  Prometheus metrics are aggregate counters/gauges without
  address/pool labels. Dashboards link to the JSON endpoints for the
  drill-down.
