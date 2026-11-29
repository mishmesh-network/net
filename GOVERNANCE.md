# Governance

## Current model: founder-led (pre-alpha)

During the design phase the project is led by its founder, who has the final say. Decisions are made in public (discussions, ADRs, RFCs) whenever possible.

## Roles

| Role | Who | Rights |
|---|---|---|
| Contributor | anyone with a merged contribution | listed in contributors |
| Triager | trusted contributors | label, close, assign issues |
| Maintainer | owners of an area (core, drivers, gateways, image, portal, docs) | review and merge in their area, see `.github/CODEOWNERS` |
| Steering group | founder plus maintainers (planned from v0.3) | roadmap, releases, ADR acceptance |

## Decisions

- Day-to-day: lazy consensus in pull requests.
- Architecture: [ADR](docs/adr/README.md), accepted by the steering group.
- Protocol: [RFC](docs/rfcs/README.md) with a minimum 14-day comment period.

## Money

Funds (sponsors, grants) are spent transparently and reported publicly (Open Collective or equivalent). Sponsors never get control over the protocol or the roadmap.

## Long-term goal

Move the project to a non-profit legal entity (foundation or association) once the pilot network runs, so that the network does not depend on one person or company.
