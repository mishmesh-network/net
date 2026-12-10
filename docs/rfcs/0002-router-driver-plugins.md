# RFC 0002: MishMesh Box to router driver interface and driver plugins

- Author(s): MishMesh Network contributors
- Status: Draft
- Created: 2026-12-07

## Summary

A Box turns a spare stock router into a MishMesh access point by applying one fixed
**router plan** (SSID `MM-*`, WPA2 key, channel, access point mode, DHCP, WAN, WPS
and remote administration off, a new admin password). This RFC splits the work in
two:

- a **driver core** on the Box that knows only the plan, finds the right driver for
  the connected router, runs it and checks the result over the air;
- **driver plugins**, one per router family, that know how to talk to that router.

A plugin is a directory with a manifest, preferably a declarative recipe (no code),
optionally Python for hard cases, and a recording of the router's admin UI for tests.
Plugins come from three places: the project (shipped in the image or in signed
plugin packs), a user's own Box (local only), and **guided setups**: when a user
configures an unsupported router through the Box, the Box can turn the verified steps
into a draft plugin and, with consent, send it to the project, where it becomes a
pull request.

## Motivation

There are thousands of router models and firmware versions, and every admin UI is
different. The project cannot write drivers for all of them, and a router the
project has never seen must still be usable. The router's original purpose (a cable,
ADSL or fibre router, a shop-bought router) does not matter to MishMesh: in MishMesh it is only
an access point, and its WAN plays no part.

Today the agent (`agent/internal/node`) runs one program,
`/usr/libexec/mm/router-apply`, with the router login and the plan in environment
variables; with no program the router ends in phase `needs-driver`. That contract
works for one driver but has no way to choose between drivers, to add one without
rebuilding the image, or to learn from people who set up a router by hand.

Goals:

1. Adding support for a router family is a small, reviewable change, usually without
   code.
2. Anyone can add a plugin on their own Box, or contribute it by pull request.
3. A router that a user has set up successfully by hand can become a plugin for
   everyone.
4. Plugins are tested without hardware in CI, and on real routers in the lab where
   the project has them.
5. A plugin cannot do anything except configure the router it was chosen for.

## Specification

### 1. Router plan

The plan is the only input a driver receives besides the router address and login.
It is defined in `drivers/src/mm_drivers/plan.py` (`RouterPlan`) and serialized as
JSON:

```json
{"ssid": "MM-QOHF", "wifi_key": "…", "channel_24ghz": 6, "channel_5ghz": 36,
 "access_point_mode": true, "dhcp_enabled": false, "wan_enabled": false,
 "wps_enabled": false, "remote_admin_enabled": false, "new_admin_password": "…"}
```

The core never asks a plugin to turn off DHCP on a router that has a working WAN
without the user's explicit consent (core model, section 7).

### 2. Agent to core

The agent keeps calling one program, so the agent does not change when plugins are
added. `router-apply` becomes the core's entry point:

| Input | Meaning |
|---|---|
| `MM_ROUTER_IP`, `MM_ROUTER_USER`, `MM_ROUTER_PASSWORD` | router address and current login |
| `MM_SSID`, `MM_WIFI_KEY`, `MM_NODE_ID` | as today |
| `MM_ROUTER_DRIVER` (optional) | plugin id chosen in provisioning (`router.driver`) or in the panel; skips detection |
| `MM_PLAN_FILE` (new, optional) | path to the full plan JSON; without it the core builds the plan from the variables above |

Output: one JSON object on the last line of stdout, the rest is a log for the panel
(the agent stores it; today it drops it):

```json
{"result": "configured|needs-driver|failed|needs-consent",
 "plugin": "tplink-archer-c6", "plugin_version": "1.2.0", "confidence": 0.93,
 "verified_on_air": true, "message": "…", "manual_steps": "…"}
```

Exit code 0 for `configured`, 3 for `needs-driver`, 4 for `needs-consent`, any
other non-zero for `failed`. The agent maps `result` to its phases.

### 3. Driver core

1. **Load plugins** from, in this order: the image (`/usr/lib/mm/drivers/`), signed
   plugin packs (`/var/lib/mm/drivers/`), local plugins (`/etc/mm/drivers.d/`).
   A plugin id seen twice: the later source wins only if its version is higher;
   local plugins always win and are marked `local` in the panel.
2. **Detect.** Probe the router once (HTTP(S) on the router address: status,
   headers, title, login form, favicon hash, known JSON endpoints; the gateway MAC
   vendor). Give the probe to every plugin's matchers; the highest score above 0.6
   wins. Ties and scores between 0.3 and 0.6 are shown in the panel for the user to
   choose.
3. **Apply.** Run the plugin's recipe or code with the plan.
4. **Verify over the air.** Scan with the Box's own radio for the `MM-*` SSID on the
   planned channel with WPA2. Only a passing scan gives `configured`. Where the Box
   has no radio free, `verified_on_air` is `false` and the panel says so.
5. **Never store** the login or the new admin password anywhere but the Box's
   encrypted secret store; never log them (the log is scrubbed of every secret the
   core knows).

### 4. Plugin format

One directory, `drivers/plugins/<plugin-id>/`, plugin id `<vendor>-<family>` in
lower-case kebab-case:

```text
drivers/plugins/tplink-archer-c6/
  manifest.yaml        required
  recipe.yaml          declarative steps (preferred)
  driver.py            Python code, only when a recipe cannot express the UI
  recordings/          recorded admin UI for tests (HAR, secrets removed)
  README.md            models, quirks, how it was tested
```

`manifest.yaml`:

```yaml
id: tplink-archer-c6
version: 1.2.0
vendor: TP-Link
models: ["Archer C6 v3", "Archer A6 v3"]
firmware: [">=1.1.0"]
kind: recipe                    # recipe | python
status: verified                # draft | community | verified
match:                          # detection, all optional, scored by the core
  title: ["Archer C6"]
  header: {Server: "^httpd"}
  path: ["/webpages/login.html"]
  mac_vendor: ["TP-LINK"]
capabilities: [ap_mode, dhcp_off, wan_off, wps_off, remote_admin_off, channel_24, channel_5, admin_password]
needs: []                       # e.g. [browser] when only a headless browser can drive the UI
evidence:                       # how it was verified
  - {by: lab, router: "Archer C6 v3.20", firmware: "1.1.4", date: 2026-12-01}
license: GPL-3.0-or-later
```

`recipe.yaml` is a list of steps the core interprets. A step can only talk to the
router address. Step types: `http` (method, path, form or JSON body, expected
status), `extract` (a value from a response by CSS selector, JSONPath or regex into
a variable, e.g. a CSRF token or session id), `login` (one of the common schemes:
form, HTTP basic, digest, JSON token, salted hash), `set` (a named plan field to a
request field, with value mapping such as `true -> "1"`), `wait`, `reboot`, and
`browser` (click and fill by selector, only with `needs: [browser]`). Values come
only from the plan, the login and extracted variables:

```yaml
- login: {scheme: form, path: /cgi-bin/login, user: user, password: pass, token: {extract: {regex: 'stok=(\w+)'}}}
- http:
    path: /cgi-bin/wireless?stok={token}
    form: {ssid: "{plan.ssid}", psk: "{plan.wifi_key}", channel: "{plan.channel_24ghz}", wps: "{plan.wps_enabled|onoff}"}
    expect: 200
- set: {plan: dhcp_enabled, path: /cgi-bin/lan?stok={token}, field: dhcp_server, map: {false: "0"}}
```

`driver.py` implements the interface from `drivers/README.md` (`detect`, `login`,
`apply`, `verify`) and receives an HTTP client that only reaches the router address.
Python plugins need a maintainer's code review and are never accepted from a guided
setup.

### 5. Guided setup that becomes a plugin

For a router without a plugin (`needs-driver`):

1. The panel opens the router's admin UI **through the Box** (a reverse proxy on the
   panel, e.g. `http://10.42.1.1/router/`), next to a checklist built from the plan:
   SSID, key, channel, AP mode, DHCP off, WAN off, WPS off, remote admin off, new
   password.
2. The Box records the requests the user makes through the proxy and ticks the
   checklist when it sees a matching value sent.
3. After the user finishes, the core runs the over-the-air check. Only a passing
   check continues.
4. The Box writes a **draft plugin**: manifest (`status: draft`, matchers from the
   probe), a recipe generated from the recorded requests (values replaced by plan
   fields, tokens turned into `extract` steps) and the recording with every secret,
   serial number and MAC address removed.
5. The panel shows the draft and asks for consent to share it. With consent, the Box
   sends it to the project's intake endpoint (the provisioning worker). Nothing is
   sent without consent; the draft also stays as a local plugin, so the same Box can
   redo the setup after a factory reset.
6. The intake runs the checks from section 6 and opens a pull request from a bot
   account, labelled `area: drivers`, `plugin: draft`. If a plugin for the same
   model exists, the draft is attached to it as additional evidence instead.

A draft from one user becomes `community` after review, and `verified` after a
second independent success or a run on a lab router.

### 6. Contributing a plugin by pull request

Anyone can add or change a plugin with a pull request (template
`.github/PULL_REQUEST_TEMPLATE/router-plugin.md`). CI (`drivers` workflow) checks:

- the manifest against `spec/router-plugin.schema.json`, and the recipe against its
  schema;
- replay: the recipe or code runs against the recording and must produce the
  requests that set every plan field it claims in `capabilities`;
- isolation: in replay every request goes to the router address only;
- secrets: no password, token, serial number or MAC address in the recording or the
  manifest;
- licence header and DCO sign-off, as for all code.

Where the lab has the router model (docs/guides/test-environments.md), the `Lab
bench` workflow runs the plugin on the real router as well. A `router_report` issue
can link to a plugin PR.

### 7. Distribution

- Plugins with status `community` or `verified` ship in every MishMesh OS image.
- Between releases the project publishes a **plugin pack** (a tarball of plugin
  directories plus an index) signed by the release workflow. The Box checks
  the signature, then installs the pack to `/var/lib/mm/drivers/`. Unsigned packs
  are refused.
- Local plugins in `/etc/mm/drivers.d/` are allowed without a signature, because the
  Box owner put them there; the panel marks them `local`.

## Security and privacy considerations

- The router login and the new admin password never leave the Box and are never
  logged; drafts and recordings are scrubbed before they are shown or sent, and CI
  rejects recordings that still contain secrets.
- Recipes are data, not code. The interpreter only sends requests to the router
  address, so a malicious recipe can at worst misconfigure the router it targets.
- Python plugins can run arbitrary code on the Box, so they come only from the signed
  image or packs after review, or from the owner's own `/etc/mm/drivers.d/`.
- The over-the-air check stops a wrong plugin from reporting success.
- The guided-setup proxy is reachable only from the Box's local panel, needs the
  panel login, and stops when the setup ends.
- Sharing a draft is opt-in and sends only the scrubbed draft, the router model and
  firmware, never the user's network names, addresses or location.

## Legal and spectrum considerations

The plan only uses channels allowed in the Box's configured country, and a plugin
cannot set transmit power or channels outside the plan. Recordings of vendor admin
UIs are kept to the requests and responses needed for tests, not whole firmware
assets. Plugins are GPL-3.0-or-later like the rest of the repository.

## Alternatives

- **One Python driver per model, no recipes.** Simplest to start with, but every
  change needs code review and guided setups could not produce plugins.
- **Only the headless browser (Playwright) for every router.** Works for almost every
  UI but is heavy on a Raspberry Pi and breaks when the UI layout changes; kept as the
  `browser` step for routers that need it.
- **Flash OpenWrt.** Clean where supported, but most stock routers are not, and
  flashing is risky and irreversible for users; out of scope for automatic setup.
- **TR-069, UPnP or vendor apps.** Not available or not under the user's control on
  most routers.

## Unresolved questions

1. The exact recipe step language and its JSON Schema (first version from the first
   three plugins written by hand).
2. How much of the generated recipe needs a maintainer's touch in practice.
3. Intake endpoint abuse limits (rate limits, size limits, spam).
4. Whether a plugin pack should be able to revoke a plugin that turned out harmful.
5. Firmware version matching when the UI does not show the version before login.
