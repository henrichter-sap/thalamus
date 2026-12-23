---
title: Gateway Integrations
order: 20
---

# Gateway Integrations

Thalamus exposes every ready `Model` under one OpenAI-compatible endpoint. It
does not route traffic itself, but uses a gateway data plane,
[agentgateway](https://agentgateway.dev) by default. Native support for other
data planes will follow. See the [Architecture](/docs/thalamus/architecture)
for how the pieces fit together.

## Access a model

Reach the gateway through its external address, or forward its Service to your
machine. With the native provider, the gateway is `inference-gateway` in the
`thalamus` namespace:

```bash
kubectl port-forward svc/inference-gateway 8080:80 --namespace thalamus
```

`/v1/models` lists all models the gateway serves. Use one of the listed names
as `model` in a request:

```bash
curl http://localhost:8080/v1/models
curl http://localhost:8080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "<model>",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

Any OpenAI-compatible client works the same way with
`http://localhost:8080/v1` as its base URL. Other APIs, such as Anthropic
Messages, are served on the same endpoint.

## Authentication, token counting, rate limits

Policies are configured on the gateway of the provider. For the native
provider, see its
[gateway policy guide](https://thalamus-ai.github.io/provider-native/main/gateway-integrations).
Everything else is described in the
[agentgateway documentation](https://agentgateway.dev/docs/kubernetes/latest/).

## Related

- [Getting Started](/docs/getting-started/)
- [Architecture](/docs/thalamus/architecture)
