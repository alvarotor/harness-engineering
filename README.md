# Harness Engineering

A reusable product template: a way of working for AI agents and humans, plus a first architecture for a
Go and TypeScript product. It has no product features yet. Each product is a new repository created from
this one.

**Template only:** the template keeps no decision records or specs; see [`CONTRIBUTING.md` "Template only: Changing the template"](CONTRIBUTING.md#template-only-changing-the-template).

## What it contains

- **Architecture:** Traefik as the only exposed container, gRPC between Go services, one Postgres database per
  service. See [ARCHITECTURE.md](ARCHITECTURE.md).
- **Process:** lanes S, M and L, owner approvals and OpenSpec changes. See [AGENTS.md](AGENTS.md) and
  [docs/agents/](docs/agents/README.md).
- **Validation:** `make check` runs the harness rules (structure, decisions, agents, docs), the Go tests with coverage,
  lint and the OpenSpec validation. Security scans (`make vuln`, `make secrets-scan`, `make image-scan`) run in CI.
- **Local stack:** Traefik, Postgres and Mailpit, started with Docker Compose.

## Requirements

- `make`
- Go 1.27.5 or newer (`go.mod` requires `go 1.27.5`)
- golangci-lint, for lint
- OpenSpec CLI, and Node.js to run it
- buf, for contracts (used from the first gRPC call)
- Docker with Compose v2, for the local stack and image scans

`make doctor` lists any missing developer tools.

## Getting started

Any AI tool reads [`AGENTS.md`](AGENTS.md); humans follow [`docs/agents/README.md`](docs/agents/README.md).

```sh
make help         # list every target
make check        # run all validations (run before every handoff)
make up           # start the local stack and wait until healthy (needs port 80 free)
make down         # stop it; volumes are kept
```

## Starting a product

Follow [docs/standards/new-product.md](docs/standards/new-product.md). The first step is to create the repository
from this template, then rename the project with `make rename slug=<product-slug>`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
