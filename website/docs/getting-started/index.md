---
title: Getting Started
order: 10
---

# Getting Started

Install the Thalamus core, add a provider, and send a chat request through the
OpenAI-compatible endpoint.

::: warning Work in progress
The core currently ships the `Model` and `Provider` CRDs only. The core gateway
controller and the translation of core `Model`s by providers are in progress,
see [#1](https://github.com/thalamus-ai/thalamus/issues/1). Until then, follow
the provider guide in step 2 end to end.
:::

## Prerequisites

- A Kubernetes cluster with [kubectl](https://kubernetes.io/docs/tasks/tools/)
  access and Helm v3.x.
- Network access to the container registries and Hugging Face for downloads.

## 1. Install the core CRDs

```bash
kubectl apply -f https://raw.githubusercontent.com/thalamus-ai/thalamus/main/config/crd/bases/core.thalamus.cloud_models.yaml
kubectl apply -f https://raw.githubusercontent.com/thalamus-ai/thalamus/main/config/crd/bases/core.thalamus.cloud_providers.yaml
```

## 2. Install a provider

A provider runs models on one runtime. Install it with its own guide:

- [Native provider](https://thalamus-ai.github.io/provider-native/main/getting-started):
  vLLM and llm-d. Serves a small model on CPU, no GPU needed.

## 3. Deploy a model

A core `Model` names the weights, the engine, and the provider that runs it:

```yaml
apiVersion: core.thalamus.cloud/v1alpha1
kind: Model
metadata:
  name: qwen3-8-27b
spec:
  replicas: 1
  weights: hf://qwen/qwen3.8-27B
  engine:
    image: docker.io/vllm/vllm-openai:v0.27.0
  providerRef:
    name: my-provider
```

## 4. Send a request

List the available models, then send a chat request with one of the listed
model names to the gateway endpoint:

```bash
curl http://localhost:8080/v1/models
curl http://localhost:8080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "<model>",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

See [Gateway Integrations](/docs/guides/gateway-integrations) for how to reach
the endpoint.

## Next steps

- Learn how the pieces fit together in the [Architecture](/docs/thalamus/architecture).
- Set up authentication and rate limits on the native provider with its
  [gateway policy guide](https://thalamus-ai.github.io/provider-native/main/gateway-integrations).
