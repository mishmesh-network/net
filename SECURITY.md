# Security Policy

MishMesh is pre-alpha software. Still, we take security seriously from day one, because a mesh network is only useful if people can trust it.

## Supported versions

| Version | Supported |
|---|---|
| `main` | yes |
| `< 0.1` pre-releases | best effort |

## Reporting a vulnerability

Please **do not** open a public issue.

- Use [GitHub private vulnerability reporting](https://github.com/mishmesh-network/net/security/advisories/new), or
- write to <security@mishmesh.network> (PGP key: to be published at `https://mishmesh.network/.well-known/security.txt`).

Include affected component, version or commit, reproduction steps and impact. We acknowledge within **3 working days** and aim to publish a fix and advisory within **90 days**, coordinated with you. We credit reporters who wish to be credited.

## Scope

In scope: `mm-agent`, router drivers, gateways, the Box Pro image, the OpenWrt feed, reference configs, local services, update signing, node identity, the registry and the website.

Out of scope: vulnerabilities in third-party router firmware itself (please report to the vendor; we are happy to help), and in upstream projects such as Reticulum or Yggdrasil (report upstream, and tell us if MishMesh is affected).

## Design principles

- Router admin credentials never leave the MishMesh Box.
- One node master key, ideally in a secure element (ATECC608 or TPM 2.0), signs the Yggdrasil key and the Reticulum identity.
- Updates are signed; the Box refuses unsigned images.
- No central server is required for the network to work.
