# Contributing to MishMesh Network

Thank you for helping build a network that belongs to people. This guide explains how to propose changes and what we expect from a contribution.

By taking part you agree to follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to contribute

| You are | Start here |
|---|---|
| Owner of an unused router | Open a [router report](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml) with the model, firmware version and screenshots of the admin UI |
| Developer (Go, Python, networking, OpenWrt, embedded Linux) | Issues labelled `good first issue` or `help wanted` |
| Radio amateur, or user of Meshtastic, MeshCore, Reticulum, LoRa APRS, MeshCom or another open mesh | Gateway design in [docs/architecture/gateways.md](docs/architecture/gateways.md) |
| Writer or translator | [docs/community/translations.md](docs/community/translations.md) |
| Designer | Portal UI, enclosures, antenna mounts, diagrams |
| Field tester | Range tests and node reports in the [wiki](https://github.com/mishmesh-network/net/tree/main/wiki) |

## Before you start

1. **Search first.** Check [issues](https://github.com/mishmesh-network/net/issues) and [discussions](https://github.com/mishmesh-network/net/discussions).
2. **Small fixes** (typos, docs, small bugs): open a pull request directly.
3. **Larger changes** (new protocol behaviour, new component, breaking change): open a discussion in the *Ideas* category first. Architectural decisions are recorded as [ADRs](docs/adr/README.md); protocol changes go through an [RFC](docs/rfcs/README.md).

## AI assistance and human review

MishMesh is developed with the help of AI assistants. Read [AI_POLICY.md](AI_POLICY.md) before contributing. In short: you must understand and answer for every line you submit, leave AI tool signatures out of commits and pull request descriptions, and every pull request is reviewed and approved by a human maintainer before merge. This repository never contains, forks or re-implements Reticulum code.

## Development setup

```bash
git clone https://github.com/mishmesh-network/net.git
cd net
pre-commit install

# Agent (Go 1.22+)
cd agent && go test ./... && cd ..

# Router drivers (Python 3.10+)
cd drivers && python -m venv .venv && . .venv/bin/activate
pip install -e ".[dev]" && pytest && cd ..
```

Documentation preview:

```bash
pip install mkdocs-material
mkdocs serve
```

## Workflow

1. Fork the repository and create a branch from `main`: `feat/short-description`, `fix/…`, `docs/…`.
2. Make focused commits using [Conventional Commits](https://www.conventionalcommits.org):
   `feat(driver): add TP-Link Archer C6 v3 driver`, `fix(portal): …`, `docs: …`.
3. Add or update tests and documentation.
4. Run `pre-commit run --all-files` and `pytest`.
5. Open a pull request and fill in the template. Link the issue it closes.
6. A human maintainer reviews within about a week. At least one human approval is required for every merge; two for protocol, security or `area: rns` changes.

Pull requests from contributors outside the core team also get an automatic review comment and wait for explicit approval by the MishMesh Team before they can be merged. See [Pull request security](docs/community/pull-request-security.md).

## Commit sign-off (DCO)

We use the [Developer Certificate of Origin](https://developercertificate.org). Sign off every commit:

```bash
git commit -s -m "feat: …"
```

The `Signed-off-by:` line certifies that you have the right to submit the change under the licence of the files it touches. A CI check rejects pull requests with unsigned commits; fix them with `git rebase --signoff main` and force-push your branch.

## Licensing

Your contribution is licensed under the licence of the directory you change (see [LICENSING.md](LICENSING.md)): GPL-3.0-or-later for node software, AGPL-3.0-or-later for network services, Apache-2.0 for specifications and schemas, CC BY-SA 4.0 for documentation.
Start every new source file with an SPDX header, for example `// SPDX-License-Identifier: GPL-3.0-or-later`.
Do not add code whose licence is incompatible with the target directory, and never add Reticulum code ([AI_POLICY.md](AI_POLICY.md)).

## Versioning and releases

- We follow [Semantic Versioning 2.0](https://semver.org). Until `1.0.0`, minor versions may contain breaking changes.
- The changelog follows [Keep a Changelog](https://keepachangelog.com) and is generated from Conventional Commits by release-please.
- The control protocol is versioned separately from software releases (see [docs/architecture/addressing-and-transport.md](docs/architecture/addressing-and-transport.md)).

## Style

- Go: `gofmt`, `go vet`, table-driven tests.
- Python (drivers): `ruff` for lint and format, `mypy --strict`.
- Markdown: one sentence per line is welcome, `markdownlint` rules in `.markdownlint.yaml`.
- English is the language of code, commits, issues and documentation in this repository. Translations live on the website.

## Radio and legal rules for contributions

- Code that transmits on amateur bands must respect amateur rules (no encryption, call sign identification, no commercial traffic).
- Do not contribute anything that bypasses regulatory limits (power, frequency, duty cycle) or router security.
- Never commit router credentials, keys or personal data, also not in tests or fixtures.

## Recognition

All contributors are listed via the [all-contributors](https://allcontributors.org) convention, including non-code contributions.
