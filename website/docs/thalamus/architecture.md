---
title: Architecture
order: 10
---

# Architecture

Thalamus is a Kubernetes-native LLM inference service. It consists of a provider-independent core and providers that run models on a specific runtime.

It requires an AI-enabled Kubernetes cluster, for example one provided by [Gardener](https://gardener.cloud/). The underlying hardware lifecycle is managed via metal-api and wire-api. Model weights are stored in an object store, container images in an OCI registry. Thalamus' Custom Resource Definitions bundle these together as a model catalog. Operations tooling is built in via industry-standard exporters and custom extensions.

## Inference API

A single OpenAI-compatible HTTP endpoint serves all clients. Other standards, such as Anthropic Messages, are also supported. Thalamus does not route traffic itself, but integrates with a gateway data plane. 
Thalamus natively supports agentgateway as the data plane, with other integrations following in the future.

See [Gateway Integrations](/docs/guides/gateway-integrations) for how to access the models.

## Related

- [Provider Architecture](./provider-architecture)
- [Getting Started](/docs/getting-started/)
- [Native runtime architecture](https://thalamus-ai.github.io/provider-native/main/concepts/runtime)
