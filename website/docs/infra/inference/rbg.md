---
sidebar_position: 2
title: RoleBasedGroup (RBG)
description: External Kubernetes orchestration for distributed AI inference.
---

# RoleBasedGroup (RBG)

**Status: External Community Project**

[SGLang RoleBasedGroup](https://github.com/sgl-project/rbg) is a Kubernetes
API for orchestrating distributed, stateful AI inference workloads with
multi-role collaboration and built-in service discovery. RBG is an external
community project and is not a flytiger-eco repository.

## Core concepts

| Concept | Purpose |
| --- | --- |
| Role | A scheduling and rollout unit with its own specification and lifecycle policies. |
| RoleBasedGroup | A group of roles that forms one logical inference service. |
| RoleInstance | A collection of Pods with a coordinated lifecycle. |
| CoordinatedPolicy | Policies for coordinated updates and scaling across roles. |

```mermaid
flowchart LR
  Group[RoleBasedGroup] --> Router[Role: Router]
  Group --> Prefill[Role: Prefill]
  Group --> Decode[Role: Decode]
```

The roles in this diagram are illustrative. RBG supports additional role
topologies and deployment patterns described by the upstream project.

## Relationship to AI Stack for SAIL

RBG belongs in the inference orchestration layer. It complements inference
engines such as SGLang and vLLM rather than replacing them. This website
provides navigation to RBG concepts and examples but does not include RBG in
the `sail-infra-stack` deployment manifest.

Continue to the [RBG and SGLang blueprint](../../blueprints/inference/rbg-sglang.md)
for aggregated and Prefill/Decode-disaggregated example links. The
[upstream documentation](https://rolebasedgroup.github.io) is the source of
truth for installation, API versions, and migration instructions.
