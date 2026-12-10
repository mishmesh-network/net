# 0005. Own repository, no fork of Reticulum, explicit AI policy

- Status: Accepted
- Date: 2026-11-28

## Context

Options were: contribute to `markqvist/Reticulum` (not possible, mirror only), fork it (non-OSI licence, community dispute, author's opposition to AI-derived code), join a community fork (good relationship, too narrow a scope), or build an own integration repository.

## Decision

`mishmesh-network/net` is an integration project in the style of Freifunk Gluon. It contains no Reticulum code. Reticulum is an optional external dependency, installed unmodified. MishMesh code that interfaces with Reticulum is written and reviewed by humans. The repository has an [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md) and every pull request requires human review.

## Consequences

Clear licensing, respect for upstream wishes, and an open statement that MishMesh uses AI assistance under human responsibility.
