---
sidebar_position: 2
title: RBG and SGLang
description: External RBG examples for aggregated and disaggregated SGLang inference.
---

# RBG and SGLang

**Status: External Community Examples — Not Locally Verified**

The [SGLang RBG repository](https://github.com/sgl-project/rbg) provides
inference examples that use RoleBasedGroup to coordinate aggregated and
Prefill/Decode-disaggregated services. These links point to upstream examples;
they are not presented as validated AI Stack for SAIL blueprints.

## Aggregated inference

| Pattern | Upstream example |
| --- | --- |
| Standalone | [agg-standalone.yaml](https://github.com/sgl-project/rbg/blob/main/examples/inference/agg-standalone.yaml) |
| Leader/worker | [agg-leader-worker.yaml](https://github.com/sgl-project/rbg/blob/main/examples/inference/agg-leader-worker.yaml) |

## Prefill/Decode disaggregation

| Pattern | Upstream example |
| --- | --- |
| Standalone | [pd-disagg-standalone.yaml](https://github.com/sgl-project/rbg/blob/main/examples/inference/pd-disagg-standalone.yaml) |
| Leader/worker | [pd-disagg-leader-worker.yaml](https://github.com/sgl-project/rbg/blob/main/examples/inference/pd-disagg-leader-worker.yaml) |

## Before deployment

Use the [RBG installation guide](https://github.com/sgl-project/rbg/blob/main/doc/install.md)
and [RBG documentation](https://rolebasedgroup.github.io) to confirm the API
version, Kubernetes prerequisites, runtime compatibility, and migration
requirements. Review each upstream manifest for image, resource, and storage
settings before applying it to a cluster.

See [RoleBasedGroup infrastructure](../../infra/inference/rbg.md) for the
orchestration concepts and project boundary.
