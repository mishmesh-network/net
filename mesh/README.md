# Reference network configuration

Reference configs for the island mesh and the global overlay, tested in [`lab/`](../lab/README.md).

| Item | Reference value |
|---|---|
| Mesh radio | separate 5 GHz channel, non-DFS 36 to 48 (DFS where the driver supports it) |
| Mesh | 802.11s with forwarding off + batman-adv (`bat0`) |
| Segment size | at most a few hundred Boxes per batman-adv domain; larger areas split into segments joined over Yggdrasil |
| MTU | 1532 on the mesh interface (batman-adv adds 32 bytes); MSS clamping on the Box |
| Overlay | Yggdrasil 0.5.x, node address in `200::/8`, client `/64` in `300::/8` derived from the Box key |
| Client IPv4 | local only, `10.x.y.0/24` or `100.64.0.0/10` per Box, NAT44 towards MishMesh services |
| QoS | CAKE / fq_codel; voice > messages > pages > files |
| Bridges | WireGuard over internet (MishMesh traffic only), 5 GHz PtP |
