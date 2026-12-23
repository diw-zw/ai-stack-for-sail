---
title: Observability
---

# Observability

Observability documentation connects SAIL device telemetry with node, service,
and workload monitoring.

## Existing components

[device-exporter-for-sail](../../infra/base/device-exporter-for-sail.md) is
the primary Prometheus exporter project for SAIL accelerator telemetry. Its
repository describes device, memory, interconnect, profiling, and MIG metrics
with Pod mapping.

## Planned guidance

- Metric collection and scrape configuration.
- Dashboard organization.
- Device-to-Pod correlation.
- Inference service metrics and tracing.
- Alert design and diagnostic workflows.

Consult the exporter repository for current metric names and labels. The
planned topics above do not claim that ready-made dashboards or alerts are
already provided.
