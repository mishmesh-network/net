# 0002. Stock router as access point, MishMesh Box as the brain

- Status: Accepted
- Date: 2026-11-28

## Context

About 87% of unused routers cannot be flashed and about 97% of ISP gateways cannot run our software. Only about 25% offer repeater, client or WDS modes. A stock router cannot form a mesh on its own.

## Decision

The stock router is configured only as an access point. A small Linux computer (MishMesh Box) wired to it does configuration, meshing (with its own radio), routing and services. Flashable routers may run MishMesh natively as an option.

## Consequences

Works with almost any router. Adds the cost of a Box and a USB radio per node. Driver development for many router UIs becomes a key community task.
