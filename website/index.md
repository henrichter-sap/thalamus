---
layout: home

hero:
  name: Thalamus
  text: Sovereign AI Infrastructure
  tagline: >
    A sovereign, vendor-neutral and Kubernetes-native inference service with pluggable inference runtimes and native runtime, based on vLLM, llm-d, and the Gateway API inference extension.
  image:
    src: /brand/logo.svg
    alt: Thalamus
  actions:
    - theme: brand
      text: Get Started
      link: /docs/getting-started/
    - theme: alt
      text: View on GitHub
      link: https://github.com/thalamus-ai/thalamus

features:
  - icon: 🎬
    title: Demo
    details: >
      See the native provider in action: stack deployment on a Gardener
      cluster, images in Keppel, and the OpenAI-compatible API endpoint.
    link: https://thalamus-ai.github.io/provider-native/main/demo
    linkText: Watch the demo

  - icon: 🛠️
    title: IPCEI-CIS Workshop
    details: >
      Highlights from our 2026 hackathons in Potsdam: a model artifact
      lifecycle with OCI-native model distribution, Open Component Model
      integrations, and a Naira plugin for Thalamus.
    link: /community/ipcei-cis-workshop/
    linkText: Read more

  - icon: 🔌
    title: Backend Hackathon
    details: >
      From our November 2026 hackathon with the IronCore team: a central,
      backend-independent API with out-of-tree providers, so new inference
      backends can be added without touching the core repository.
    link: /community/backend-hackathon-2026/
    linkText: Read more

  - icon: 🏗️
    title: Architecture
    details: >
      A provider-independent core with one inference API, and providers
      that run models on different runtimes. Learn how the pieces fit together.
    link: /docs/thalamus/architecture
    linkText: Architecture overview
---
