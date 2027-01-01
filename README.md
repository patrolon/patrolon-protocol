<div align="center">

<h1>📜 Patrolon Protocol</h1>

<h3>Your infrastructure. Always on patrol.</h3>

<p><b>One contract, shared by every part of Patrolon.</b></p>

<p>
  <a href="https://github.com/patrolon/patrolon-protocol/actions/workflows/ci.yml"><img src="https://github.com/patrolon/patrolon-protocol/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <img src="https://img.shields.io/badge/license-Apache_2.0-3DD6A3?style=for-the-badge" alt="license Apache 2.0">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27">
  <img src="https://img.shields.io/badge/TypeScript-types-3178C6?style=for-the-badge&logo=typescript&logoColor=white" alt="TypeScript types">
</p>

<p>
  <a href="https://patrolon.dev/docs"><img src="https://img.shields.io/badge/📖_Read_the_documentation-patrolon.dev%2Fdocs-3DD6A3?style=for-the-badge&labelColor=0d1117" height="48" alt="Read the documentation at patrolon.dev/docs"></a>
</p>

<p>
  <a href="https://github.com/patrolon/patrolon-core">🧠 Core</a> ·
  <a href="https://github.com/patrolon/patrolon-admin">🖥️ Admin</a> ·
  <a href="https://github.com/patrolon/patrolon-agent-linux">🐧 Agent</a> ·
  <a href="https://github.com/patrolon/patrolon-dockerproxy">🚧 Docker proxy</a> ·
  <b>📜 Protocol</b>
</p>

</div>

The contract between the components of Patrolon, a self hosted monitoring
system for servers, containers and UPS units. It holds Go types and message names
for Core and the agents, and TypeScript declarations for the apps.

## ✨ Highlights

| Feature | What you get |
|---|---|
| 🧱 **No dependencies** | No runtime logic beyond validating a message envelope |
| 🐹 **Go types** | For Core and the agents |
| 🔷 **TypeScript declarations** | For the apps |
| ➕ **Stable** | Protocol version 1 only gets additions |

## 🗺️ Who speaks it

```mermaid
flowchart LR
  protocol[Protocol] --> core[Core]
  protocol --> agent[Agents]
  protocol --> apps[Mobile app and admin page]
  protocol --> relay[Push relay]
```

## 📖 Documentation

Setup, configuration and everyday use live on the website.

| Guide | Inside |
|---|---|
| **[Architecture](https://patrolon.dev/docs/en/guide/architecture.html)** | Parts, data flow and trust |
| **[Scripts and REST ingest](https://patrolon.dev/docs/en/integrations/rest-ingest.html)** | Send your own sources |

## 🛡️ Security promise

* Identity is proven with Ed25519 signatures, and notification payloads travel encrypted.

The full picture, limits included, is on the **[security page](https://patrolon.dev/docs/en/security.html)**.

## 🧪 Development

`go test -race ./...` runs the tests. More in the **[development guide](https://patrolon.dev/docs/en/development.html)**.

## 🏷️ Releasing

Merge a pull request. When it changes what is shipped (`feat`, `fix`, `perf`,
`refactor`, `revert` or a dependency update), CI releases the next patch version
and tags it.

## ⚖️ License

[Apache License 2.0](LICENSE), see also [NOTICE](NOTICE).

Copyright (C) 2026 Orkun KARAKUŞ

The "Patrolon" name and logo belong to Orkun KARAKUŞ. Derived products must use a different name and logo.

<div align="center">
<br>
<sub>🛡️ Patrolon by <a href="https://orkunkarakus.com">Orkun KARAKUŞ</a></sub>
</div>

## 👨‍💻 Author

<div align="center">

<a href="https://orkunkarakus.com">
  <img src="docs/images/author.svg" width="100%" alt="Designed and built by Orkun KARAKUŞ">
</a>

<p>
  <a href="https://orkunkarakus.com"><img src="https://img.shields.io/badge/🌍_orkunkarakus.com-3DD6A3?style=for-the-badge" alt="orkunkarakus.com"></a>
</p>

</div>
