---
title: Troubleshooting
---

# Troubleshooting

Use this section as the common entry point for diagnosing AI Stack for SAIL
issues. Start by identifying the affected layer and collecting evidence before
changing the deployment.

## Diagnostic layers

1. Infrastructure bundle and component releases.
2. Node health and accelerator discovery.
3. Kubernetes allocation and scheduling.
4. Device and service telemetry.
5. Training or inference workload logs.

## Related component

[node-problem-detector-for-sail](../../infra/base/node-problem-detector-for-sail.md)
is the existing node problem detection project. Consult its repository for the
checks and deployment behavior it currently supports.

Detailed runbooks will be added with reproduction steps, expected evidence,
and verified remediation procedures. No generic runbook should be interpreted
as a substitute for component-specific diagnostics.
