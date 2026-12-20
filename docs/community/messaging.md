# How we describe MishMesh

This page is the reference for every text about MishMesh Network: README files, the website, presentations, videos, recruitment and funding texts. Use it so that all of them say the same thing, in the same order, and promise only what the design delivers.

## The core message

> MishMesh Network is an open mesh network built from routers people already own. It belongs to the people who run it: private by design, with no company in control, no tracking and no subscription. It works with the internet and without it, so it also keeps people connected where or when the internet is not there.

Short version (one line): **A private, people-owned network. No company in control, no tracking, free to use. Works with or without the internet.**

### Two scenarios, promoted together

One does not exclude the other. Every campaign text may lead with either scenario, and both stay in the story:

- **Independent of corporations:** privacy, no company in control, no tracking, free to use, shared ownership.
- **Independent of the internet:** islands keep working offline, in dead zones, at events, during an outage or a disaster, and for anyone who simply does not want to depend on a provider.

Neither is "just an extra". What stays out is fear: we describe what the network can do, not a prediction that the internet will fail.

## Independent connections between people

The founder's framing (2026-12-19):

> The MishMesh Network project is not meant to replace the internet. It is a project that lets us build independent connections between people. The network is built from all the devices that now lie around unused. It is free and fully independent of corporations. It is built by the community.

What this means when you talk to people who value freedom and independence (FOSS developers, privacy groups, community networks such as Freifunk or Guifi, radio amateurs, makers, right-to-repair and local self-reliance groups):

- **Not a replacement, a second path.** We keep using the internet. MishMesh adds connections that belong to us, between neighbours, friends, villages and towns. The internet can even serve as one of the bridges between islands.
- **Independent of corporations.** Nobody can switch it off for everyone, change the terms overnight or sell the users. Each node is owned by the person who runs it.
- **Private by design.** Encrypted between nodes, nothing logged, no profiles.
- **Free and shared.** No subscription and no bill for talking inside the network; open code (GPL/AGPL), open specs and open data.
- **Any unused device.** Any spare router, phone or small computer that meets the requirements can become part of it.
- **Built by the community.** Anyone can add a node, a bridge, a translation or a line of code; decisions are made in the open.

Keep the honesty rules from [What we do not say](#what-we-do-not-say): MishMesh is not Tor, not free internet access, and amateur-radio gateways stay unencrypted. Avoid "revolution", "take down the corporations", "anonymous" and "will replace the internet"; avoid political fights. Freedom here means independence, ownership and privacy, not a campaign against anyone.

### Personal messages to people you know

For a person you know well who shares these views and works on similar projects. Rules: write their name, mention something you share (a talk, their project), use one link, ask for their opinion rather than an action, no hashtags, and do not paste the same text to many people at once. Replace the parts in [brackets].

1. Short and direct:
   > Hi [name], I've been working on something I think you'll like. It's called MishMesh Network. We're not trying to replace the internet. The idea is to build independent connections between people, out of devices that sit unused in drawers anyway: any spare router, phone or Raspberry Pi. No company in the middle, no tracking, free to use, built by the community. It's early days and everything is open: <https://mishmesh.network>. I'd really like to hear what you think, especially with your experience from [their project].

2. About freedom:
   > Hey [name], remember when we talked about how little of the internet still belongs to us? I've started doing something about it. MishMesh Network is a mesh network people build themselves from hardware they already have and don't use. It doesn't replace the internet, it adds a second path: connections between neighbours, friends and villages that don't depend on any corporation, and where nobody builds a profile of you. To be fair about it: it's not Tor and it's not free internet access, it's simply a network we share. If you have a moment, have a look: <https://mishmesh.network>. Your thoughts would mean a lot, critical ones too.

3. For a technical peer:
   > [Name], a quick one, since I know you're into this. I'm building an open project called MishMesh Network: any unused router becomes an access point, and a small computer next to it, running our OS, configures it and joins a mesh (batman-adv and Yggdrasil, compatible with Reticulum, bridges to Meshtastic and MeshCore in progress). The point isn't to replace the internet, it's to have our own independent connections between people: no companies, no tracking, free and shared. Code: <https://github.com/mishmesh-network/net>. No ask, really, but your take would help a lot. Happy to chat on a call or on Discord sometime.

## The order of reasons

1. **Privacy.** Traffic between nodes is encrypted. No central server stores messages or builds profiles. We collect nothing we do not need.
2. **No company in control.** No operator, no shareholders, no terms of service that change overnight, no single switch.
3. **Free to use.** No subscription, no SIM card, no bill for talking inside the network. People use hardware they already have.
4. **Shared ownership.** Neighbours build the network together and own it together. Those who run nodes decide how it grows.
5. **Independent of the internet.** Islands work without the internet, so the same network keeps people connected in a dead zone, at an event, in a blackout or a disaster. This is the second scenario we promote, on equal terms with the first four.

## Any, not old

In main descriptions say **any** unused router, phone or computer, not "old". Hardware does not have to be old: a spare, replaced or brand-new device works the same way. Helper text may add that "any" also includes old devices from a drawer, with one condition for routers: an old router is fine if it can still be secured, which means it cannot be broken into with the right settings (for example WPA2 or WPA3, never WEP or an open network). Stay honest: any device is the principle, not a promise; it still has to meet the requirements (see [hardware](../guides/hardware.md) and the supported models lists).

- Say: "any unused router", "any spare phone", "any computer next to the router".
- Helper text for routers: "An old one is fine too, as long as it can be secured (WPA2/WPA3, not WEP)."
- Avoid as the main term: "old router", "old phone", "second life for old devices".
- Proper names (Phone Gate, Spot, Box) stay; their descriptions say "any".

## Open to every open protocol

MishMesh is **open to every communication protocol that is open source and still developed**, on LoRa or any other medium. Anyone who wants a bridge to another network can build one: a gateway is a pluggable block, and the core never has to change for a new network. The project documents and ships bridges only to networks that are open source (OSI licence, or an open protocol with an open implementation), active in the last 12 months and legal to bridge. Comparison and current candidates: [open mesh and LoRa projects](../research/open-mesh-projects.md).

- Say: "bridges to Meshtastic, MeshCore, Reticulum and other open networks", "open to every open protocol".
- Avoid: lists that suggest only Meshtastic and MeshCore matter, or promises of bridges to closed networks.
- Be honest about Reticulum: the protocol is public, the reference software is not OSI open source; MishMesh uses it only as an optional external dependency and prefers the open implementations (microReticulum, Reticulum-rs).

## What we do not say

- We do **not** say that the internet or mobile networks will fail. They are reliable today and well built, and MishMesh does not depend on them failing. Working without the internet is a real capability we promote; describe it as something the network can do (dead zones, events, outages, choosing not to depend on a provider), not as a warning. Avoid fear openings such as wars or "when the network goes dark".
- We do **not** promise anonymity. MishMesh is not Tor. Neighbouring nodes can see that traffic passes through them, and the node map shows approximate locations of nodes that opt in.
- We do **not** say "free internet". Talking inside the network is free; MishMesh is not an internet provider and does not share an internet exit.
- We do **not** say "fully encrypted everywhere". Amateur-radio gateways must stay unencrypted by law, and SMS or messenger gateways leave the MishMesh network.
- We do **not** say "nobody can ever read your messages". Say what is true: links between Boxes are encrypted end to end, content is not logged, and end-to-end encrypted apps (for example LXMF/Sideband) protect content even from the Boxes in between.

## Facts the claims rest on

| Claim | Basis |
|---|---|
| Encrypted between nodes | Yggdrasil encrypts end to end between Boxes; WireGuard on bridges; WPA2/WPA3 on access networks ([security](../architecture/security.md)) |
| No central server, no company | Identity is a key on the node; certificates are signed by Anchors, not a central server; islands work with no internet ([overview](../architecture/overview.md)) |
| No tracking | No logs of user content; only aggregated metrics; registry holds public keys and a 300 to 500 m area only |
| Free to use | No subscription or SIM; only the cost of your own hardware and electricity (about 100 to 150 PLN a year per node) |
| Shared ownership | Open code, open protocols, open node map; operators decide how the network grows; contribution points, no token sale |

## Wording bank

| Instead of | Say |
|---|---|
| "keeps working when the internet fails" | "belongs to the people who run it, and also works without the internet" |
| "for blackouts and disasters" | "for everyday private communication, and for places and moments without the internet" |
| "built from old routers" | "built from any unused router (an old one is fine too, if it can be secured: WPA2/WPA3, not WEP)" |
| "Resilience over convenience" | "Owned by its people" |
| "Safety for your family" | "Privacy for your family" |
| "Censorship: no switch to turn off" | "No company in control" |
| "Bridges to Meshtastic and MeshCore" | "Bridges to Meshtastic, MeshCore, Reticulum and other open networks" |

Polish versions of these texts live in the founder's working documents (Google Drive, PL).
