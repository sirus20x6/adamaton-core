# Prometheus rules — Adamaton observability daemons

This directory holds the Prometheus alerting-rules files for the v1.0
observability daemons. Each alert in every file maps 1:1 to a `## Alarm:`
heading in the matching runbook; `runbook_url` deep-links to the
GitHub-rendered anchor so on-call lands directly on the recovery steps.

| File | Daemon | Runbook | Group name |
| --- | --- | --- | --- |
| `audit-monitor.rules.yml` | `p2p/eth/auditmonitor` | [`../RUNBOOK-AUDIT.md`](../RUNBOOK-AUDIT.md) | `adamaton_audit_v1_0` |
| `federation-monitor.rules.yml` | `p2p/eth/federationmonitor` | [`../RUNBOOK-FEDERATION.md`](../RUNBOOK-FEDERATION.md) | `adamaton_federation_v1_0` |

## audit-monitor.rules.yml

`audit-monitor.rules.yml` is the alerting-rules file for the audit
subsystem. Metric names come from `p2p/eth/auditmonitor/monitor.go`.

## Wire into Prometheus

Add the file to `rule_files:` in `prometheus.yml`:

```yaml
rule_files:
  - /etc/prometheus/rules/audit-monitor.rules.yml
```

Then scrape the daemon (default CLI port `9275`):

```yaml
scrape_configs:
  - job_name: audit-monitor
    metrics_path: /metrics
    static_configs:
      - targets: ['audit-monitor-host:9275']
```

The `job="audit-monitor"` label is load-bearing — `AuditMonitorDegraded`
matches on `up{job="audit-monitor"}`. Rename in both places if needed.

## Validate

```bash
promtool check rules docs/prometheus/audit-monitor.rules.yml
# fallback when promtool isn't installed:
python3 -c 'import yaml; yaml.safe_load(open("docs/prometheus/audit-monitor.rules.yml"))'
```

## Runbook anchor format

GitHub slugifies `## Alarm: adamaton_audit_seconds_since_last_outcome > 1800`
to `#alarm-adamaton_audit_seconds_since_last_outcome--1800` (colons/`>`
stripped, spaces become `-`, `> ` leaves a double hyphen). Replace the
`{{ $externalURL }}/path-to-runbook` placeholder once the runbook is hosted.

## federation-monitor.rules.yml

`federation-monitor.rules.yml` is the alerting-rules file for the
federation subsystem. Metric names come from
`p2p/eth/federationmonitor/monitor.go`. The group name is
`adamaton_federation_v1_0`.

Alerts and runbook anchors:

| Alert | Severity | For | Runbook section |
| --- | --- | --- | --- |
| `FederationEventsStuck` | warning | 30m | `#alarm-adamaton_federation_seconds_since_last_event--1800` |
| `FederationIdentityBurnSeen` | info | 5m | `#alarm-rateadamaton_federation_identity_burns_total1h--0` |
| `FederationCreditStorm` | critical | 5m | `#alarm-high-credit-extension-burst-rateadamaton_federation_credit_extended_wei_total5m-spike` |
| `FederationRepBridgeStalled` | critical | 10m | `#alarm-no-repupdated-events-but-audits-are-firing` |
| `FederationPoolExodus` | warning | 1h | `#alarm-pool-registrations-going-to-zero--pool-sizes-shrinking` |
| `FederationMonitorDegraded` | critical | 5m | `#alarm-health-returning-non-200` |

`FederationCreditStorm` uses a v1.0-tuned threshold of 1e16 wei/sec
(~2x the DefaultGenesis per-node max credit policy of 5e15 wei =
0.005 ETH). The threshold rationale is documented in a comment in
the rule itself; if a future release changes the per-node max
policy, the threshold should track it order-of-magnitude.

`FederationIdentityBurnSeen` is intentionally `severity: info`
rather than warning/critical: identity burns are rare-and-serious and
warrant a non-rate paging policy distinct from spike alerts, so the
on-call queue gets a clean, non-noisy signal that lands in a
human-review channel.

`FederationRepBridgeStalled` requires both the audit-monitor and
federation-monitor to be scraped by the same Prometheus instance —
the rule joins `rate(adamaton_federation_reputation_updates_total[10m]) == 0`
with `rate(adamaton_audit_outcomes_total[10m]) > 0`. If the two
daemons are scraped by separate Prometheus instances, federate them
or move the rule to the federating Prometheus.

### Wire into Prometheus

Add the file to `rule_files:` in `prometheus.yml` alongside the audit
rules:

```yaml
rule_files:
  - /etc/prometheus/rules/audit-monitor.rules.yml
  - /etc/prometheus/rules/federation-monitor.rules.yml
```

Then scrape the daemon (default CLI port `9276`):

```yaml
scrape_configs:
  - job_name: federation-monitor
    metrics_path: /metrics
    static_configs:
      - targets: ['federation-monitor-host:9276']
```

The `job="federation-monitor"` label is load-bearing —
`FederationMonitorDegraded` matches on `up{job="federation-monitor"}`.
Rename in both places if needed.

### Validate

```bash
promtool check rules docs/prometheus/federation-monitor.rules.yml
# fallback when promtool isn't installed:
python3 -c 'import yaml; yaml.safe_load(open("docs/prometheus/federation-monitor.rules.yml"))'
```

## Future work

`promtool test rules` is not wired up — test-case files
(`audit-monitor.tests.yml`, `federation-monitor.tests.yml`) are tracked
separately.
