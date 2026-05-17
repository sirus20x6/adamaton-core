# Prometheus rules — audit-monitor

`audit-monitor.rules.yml` is the alerting-rules file for the audit
subsystem. Each alert maps 1:1 to a `## Alarm:` heading in
[`../RUNBOOK-AUDIT.md`](../RUNBOOK-AUDIT.md); `runbook_url` deep-links to
the GitHub-rendered anchor so on-call lands on the recovery steps. Metric
names come from `p2p/eth/auditmonitor/monitor.go`.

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

## Future work

`promtool test rules` is not wired up — test-case files
(`audit-monitor.tests.yml`) are tracked separately.
