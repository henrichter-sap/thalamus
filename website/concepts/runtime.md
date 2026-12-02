---
title: Runtime
---

# Runtime

Thalamus reconciles each [`Model`](/reference/model-crd-api) custom resource (`thalamus.cloud/v1alpha1`) into a complete per-model runtime, served behind a shared Gateway API gateway backed by [agentgateway](https://agentgateway.dev/).

![Runtime architecture](/runtime.svg)

## Reconciliation

The operator watches `Model` resources and reconciles each one into:

- **Engine** — a vLLM `Deployment` and `Service` that serve the model.
- **Endpoint Picker (EPP)** — an llm-d deployment that selects the best engine replica for each request, scored on live signals such as KV-cache utilization, queue depth, and prefix-cache affinity.
- **InferencePool** — the Gateway API Inference Extension resource that ties the EPP to the model's engine pods.
- **Routing** — a per-model `HTTPRoute` and `AgentgatewayBackend` that attach the model to the inference gateway.

The operator also keeps a model-list `AgentgatewayPolicy` in sync, so the `/v1/models` endpoint always reflects the models that are currently `Ready` in each namespace.

## Gateway

The shared inference gateway is a plain Gateway API gateway, backed by agentgateway. A body-based routing `AgentgatewayPolicy` extracts the model name from each request body and sets the Inference Extension's `X-Gateway-Base-Model-Name` header, which the per-model `HTTPRoute` matches to route the request to the right model. See [Request flow](/concepts/runtime/request-flow) for a step-by-step walkthrough.

## Artifacts and infrastructure

The `Model` deployments in Thalamus depend on additional infrastructure that needs to be provided by cluster administrators.
The container images are pulled from an OCI registry and the model weights are fetched from an object store.
The reconciled workloads run on GPU nodes prepared by the vendor GPU operators (NVIDIA, AMD, Intel), and metrics collected by Prometheus and OpenTelemetry.

### Artifact sources

A [`ModelArtifact`](/reference/model-crd-api) names its weights in `spec.base` (and optionally `spec.draft`) as a single URL:

- `hf://<org>/<repo>` — a Hugging Face Hub repository.
- `modelpack://<oci-image>` — an OCI artifact fetched with modctl.
- `s3://<endpoint-host>/<bucket>/<key-prefix>` — an anonymous download from a public S3 bucket.

S3 URLs are self-contained: the host is the S3 endpoint (for example `s3.us-west-2.amazonaws.com`, or any S3-compatible server such as MinIO), the first path segment is the bucket and the remainder is the object key prefix.
Query parameters, fragments and credentials are rejected; reserved characters in object keys must be percent-encoded.
The AWS region is inferred from regional endpoint hosts and defaults to `us-east-1` elsewhere.
Access is anonymous only — private buckets require credentials and are not supported yet.

Like `modelpack://` sources, s3 models identify by their full URL when no alias is set; set `spec.aliases` on the Model to serve them under a friendly name.

