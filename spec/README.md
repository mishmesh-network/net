# Specifications

Machine-readable interfaces of the MishMesh core. See [docs/architecture/core-model.md](../docs/architecture/core-model.md).

| File | What |
|---|---|
| `block-manifest.schema.json` | JSON Schema of a block manifest (`mm-block/1`) |
| `blocks/*.json` | example manifests: mesh link, WiFi client uplink, MeshCore gateway, setup hotspot, ZeroTier |

CI validates every manifest in `blocks/` against the schema.

## Licence

Everything in `spec/` is licensed under the [Apache License 2.0](LICENSE), so router makers and other projects can implement MishMesh in any product. See [LICENSING.md](../LICENSING.md).
