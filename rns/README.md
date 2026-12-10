# Reticulum resilience layer (configuration only)

> This directory contains **no Reticulum code**. See [AI_POLICY.md](../AI_POLICY.md).

Reticulum is an optional layer on the MishMesh Box for store-and-forward messaging (LXMF), LoRa (RNode), packet radio and island links when no fast IP link exists. It is installed **unmodified** from its official distribution and runs next to the IP core.

Planned contents:

- Example `config` for `rnsd`: `AutoInterface` on `bat0` inside an island, `BackboneInterface`/TCP to Anchors over Yggdrasil, RNode on Anchors.
- LXMF propagation node settings for Anchors.
- Notes on compatible clients: Sideband, MeshChatX, Columba, NomadNet.

Licence note: Reticulum is under the Reticulum License (not OSI-approved). It is a separate package and is not covered by the MishMesh licence.
