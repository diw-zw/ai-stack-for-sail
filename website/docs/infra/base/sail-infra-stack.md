---
sidebar_position: 2
title: sail-infra-stack
---

# sail-infra-stack

**Status: Existing Repository**

`sail-infra-stack` is the infrastructure packaging and validation CLI within
[AI Stack for SAIL](https://github.com/flytiger-eco/ai-stack-for-sail). It builds
a versioned bundle containing verified charts, rendered values, a Helmfile,
and a fallback deployment script.

## Repository boundary

The CLI is an independent Go module under `infra/`. The repository root and
`website/` directory represent the broader AI Stack for SAIL project and its
documentation, not only this infrastructure tool.

## Build a bundle

Run commands from the `infra/` directory:

```bash
go run ./cmd/sail-infra-stack pack \
  --manifest stack-manifest.yaml \
  --charts-dir ./charts \
  --version v0.1.0 \
  --output dist/
```

The output is named `sail-infra-stack-v0.1.0.tgz`. Chart bytes are verified
against the manifest before the archive is written.

## Smoke checks

```bash
go run ./cmd/sail-infra-stack smoke
```

The current smoke command exposes logging placeholders for device plugin
registration, accelerator resource allocatability, node problem detector
health, and exporter metric scraping. Placeholder checks must not be
interpreted as live cluster validation.

See the [Infra Stack README](https://github.com/flytiger-eco/ai-stack-for-sail/blob/main/infra/README.md)
for the complete manifest and deployment reference.
