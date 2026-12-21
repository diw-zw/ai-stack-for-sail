---
title: Inference Infrastructure
description: Inference engines and orchestration projects for SAIL.
---

# Inference Infrastructure

Inference infrastructure includes engines, operators, and orchestration
layers used to serve AI workloads.

| Project | Status | Role |
| --- | --- | --- |
| [sglang-for-sail](https://github.com/flytiger-eco/sglang-for-sail) | Existing Repository | SGLang inference runtime adaptation |
| [vllm-for-sail](https://github.com/flytiger-eco/vllm-for-sail) | Existing Repository | vLLM inference runtime adaptation |
| [flashinfer-for-sail](https://github.com/flytiger-eco/flashinfer-for-sail) | Existing Repository | FlashInfer operator library adaptation |
| [RoleBasedGroup](./rbg.md) | External Ecosystem | Kubernetes orchestration for distributed, stateful inference |

Scenario-oriented entry points are maintained separately under
[Inference Blueprints](../../blueprints/inference/index.md).
