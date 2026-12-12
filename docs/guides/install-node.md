# Set up a node with the MishMesh OS image

Comfortable with Linux? The [quick start](quick-start.md) covers nodes, islands and bridges in two pages.

!!! note "Status"
    Pre-alpha (December 2026). The image boots, names itself, serves the panel and stores router logins. Automatic router configuration needs a driver for your router model; until then the panel shows the few manual steps.

You need:

- a Raspberry Pi 3, 4, 5 or Zero 2 W (64-bit) with power supply (this guide), or another computer: an x86-64 PC, any spare laptop or thin client (`mm-os-…-x86-amd64`), a UEFI arm64 machine (`generic-arm64`) or an Orange Pi / Banana Pi / Luckfox board (untested images); see [Hardware platforms for MM OS](platforms.md),
- a microSD card of 8 GB or more,
- any working router (it does not need internet) and an Ethernet cable,
- a computer or phone on the same network.

## 1. Download

Get the latest `mm-os-…-rpi-arm64.img.xz` from [Releases](https://github.com/mishmesh-network/net/releases). Optional check:

```bash
sha256sum -c mm-os-*-rpi-arm64.img.xz.sha256
```

## 2. Flash

Use [Raspberry Pi Imager](https://www.raspberrypi.com/software/): *Choose OS → Use custom* and pick the `.img.xz` file, choose the card and write. You can skip Imager's "OS customisation"; you only need it if you want SSH access.

Or add the MishMesh list to Imager once (App Options → Content Repository → custom URL `https://github.com/mishmesh-network/net/releases/latest/download/` + the `….os-list.json` file name) and pick *MishMesh Network OS* from the menu.

[balenaEtcher](https://etcher.balena.io/) and `dd` work too.

**Optional, before the first start:** the card now shows a small drive called `bootfs`. Open `mm.conf` there to set your WiFi country (`wifi_country = PL`) or ZeroTier remote setup. You can also do this later in the panel.

## 3. Connect and power on

Put the card in the Pi, connect the Pi to the router with the Ethernet cable and plug in the power. Wait about 2 minutes.

## 4. Open the panel

On a computer or phone connected to the same router, open **<http://mm.local>**.

If that does not open (some Android phones and older Windows do not support `.local` names), look in your router's list of connected devices for `mm-xxxx` and open its IP address, e.g. `http://192.168.1.23`.

## 5. Set a panel password

The first page asks for a panel password. Do it within **60 minutes** of power-on (after that, unplug and plug the power again). This protects the node from other people on the network.

## 6. Enter your router's login

The router address is filled in for you. Enter the user and password you use for your router's settings page (often printed on a sticker under the router) and press **Save and check**. The login is stored encrypted on the node and never leaves it.

The panel then shows one of:

| Result | What to do |
|---|---|
| Router configured | Nothing. The node waits for neighbouring nodes. |
| Router found; automatic setup not available yet | Do the 5 steps shown in your router's settings (WiFi name `MM-xxxx`, WiFi password, WPS off, remote admin off, new admin password). Please also [report your router model](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml) so we can write a driver. |
| Router rejected the user or password | Check the login and try again. |
| Router does not answer | Check the cable and the address. |

## 7. Optional

- **WiFi country** (Settings): needed before the node's own WiFi can be used.
- **This node's own access point**: if the Pi's WiFi supports it, the node can broadcast `MM-xxxx` itself, even without a stock router.
- **Link to another point over WiFi**: join a neighbour's `MM-xxxx` network as a client link. Needs a second WiFi card if the first one is the access point.
- **Remote access (ZeroTier)**: lets the MishMesh network operator open the panel from anywhere, for example to enter router data for someone else. The operator approves the node in ZeroTier first.

## Remote setup with ZeroTier

1. Before the first start, edit `mm.conf` on the `bootfs` drive:

    ```ini
    mode = zerotier
    zerotier_network = 0123456789abcdef
    ```

2. Start the node with internet access. It joins the network and shows up as a new member in the ZeroTier controller.
3. The operator approves the member and opens `http://<its ZeroTier address>/` from anywhere.

## Personal image

The [image generator](https://github.com/mishmesh-network/net/tree/main/provisioning) can put the router login, a panel password and a binding to one router into the image before you download it. Such an image configures the router by itself on first start and refuses to work next to a different router.

## Troubleshooting

- **The panel says "Setup window closed"**: unplug the power, plug it back in, open the panel within 60 minutes.
- **Forgot the panel password**: take the card out, open `mm.conf` on any computer, set `panel_password_hash =` to a new hash made with `mm-agent hash-password`, or reflash the card.
- **Status as JSON**: <http://mm.local/api/status>.
