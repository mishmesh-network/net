# TODO

Short-term checklist for maintainers. Long-term plans live in [ROADMAP.md](ROADMAP.md); tasks become [issues](https://github.com/mishmesh-network/net/issues).

## Repository and community

- [ ] Enable Discussions categories: Announcements, Ideas, Q&A, Show and tell, Router reports, Gateways, Roadmap, Local groups
- [ ] Enable private vulnerability reporting
- [ ] Branch protection for `main`: required review by a human maintainer, required status checks
- [ ] Publish the wiki from `wiki/` (create the first page by hand, then the workflow syncs)
- [ ] Upload the social preview image `.github/assets/social-preview.png`
- [ ] Create labels from `.github/labels.yml`
- [ ] Set up GitHub Sponsors for the organisation, then update `.github/FUNDING.yml`
- [ ] Add topics: `mesh-network`, `wifi`, `community-network`, `off-grid`, `batman-adv`, `yggdrasil`, `reticulum`, `meshtastic`, `ham-radio`, `openwrt`, `resilience`

## Architecture

- [ ] Founder confirms ADR 0004 (IP core, Reticulum as resilience layer)
- [ ] RFC 0001: node identity and addressing (master key signs Yggdrasil key and Reticulum identity)
- [ ] RFC 0002: Box to router driver interface
- [ ] Threat model (W4)
- [ ] Reference `mesh/` configs and M0 lab measurements (W3)

## Code

- [ ] `mmn-agent`: config, logging, neighbour scan, role selection, health (W3)
- [ ] Driver framework with recorded-UI tests, first 5 drivers (W2)
- [ ] Box Pro image pipeline (W1)
- [ ] Example `rns/` config for Boxes and Anchors (W5, human-written)
- [ ] Portal prototype (W6)

## Decisions needed from the founder

- [ ] Licence: GPL-3.0-or-later (current proposal) or Apache-2.0
- [ ] First Box: Lite or Pro
- [ ] Pilot site (building or estate)
- [ ] Agent language confirmed: Go
- [ ] Main logo mark (A, B or C)
- [ ] Legal entity
