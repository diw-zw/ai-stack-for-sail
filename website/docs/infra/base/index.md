---
sidebar_position: 1
title: SAIL Infra Stack
description: Core infrastructure components and the sail-infra-stack tool.
---

# SAIL Infra Stack

The SAIL Infra Stack provides the infrastructure layer within AI Stack on
SAIL. Its `sail-infra-stack` CLI packages pinned component charts and generates
deployment artifacts. The CLI and its Go module live under the repository's
`infra/` directory so that the documentation website remains the primary
project focus.

## Components

| Component | Role |
| --- | --- |
| [sail-infra-stack](./sail-infra-stack.md) | Builds and validates self-contained infrastructure deployment bundles. |
| [device-plugin-for-sail](./device-plugin-for-sail.md) | Discovers SAIL accelerators and exposes allocation capabilities to Kubernetes. |
| [node-problem-detector-for-sail](./node-problem-detector-for-sail.md) | Provides the node problem detection component for SAIL infrastructure. |
| [device-exporter-for-sail](./device-exporter-for-sail.md) | Exposes SAIL accelerator telemetry to Prometheus-compatible monitoring. |
| [scheduler-for-sail](./scheduler-for-sail.md) | Hosts SAIL scheduling functionality. |
| [go-hgml](./go-hgml.md) | Provides Go bindings for the SAIL management library. |

The checked-in manifest pins chart versions, digests, deployment tiers, and
namespaces. Placeholder digests must be replaced with verified artifact
digests before building a deployable bundle.
