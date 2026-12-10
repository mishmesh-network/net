# Router drivers

Python package `mm-drivers`. A driver teaches the MishMesh Box how to configure one family of stock routers through the router's own web interface (or a local API where one exists). Drivers run **only on the Box**; credentials never leave it.

## Interface (draft, see RFC 0002)

```python
class RouterDriver(Protocol):
    vendor: str
    models: list[str]  # e.g. ["Archer C6 v3", "Archer A6 v3"]

    def detect(self, http: HttpProbe) -> float: ...  # confidence 0..1
    def login(self, session: Browser, creds: Credentials) -> None: ...
    def apply(self, session: Browser, plan: RouterPlan) -> Report: ...
    def verify(self, radio: RadioScan, plan: RouterPlan) -> Report: ...
```

`apply` sets SSID, key, channel, AP mode, turns off WPS and remote administration and sets a new admin password.

## Priorities

Start with the 20 to 30 most common models per country (market study: TP-Link, Huawei, ZTE, Sagemcom, Technicolor/Vantiva lead). Unknown models fall back to a guided step-by-step page.

Submit a [router report](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml) to get your model on the list.

## Development

```bash
cd drivers
pip install -e ".[dev,browser]"
pytest
```

Drivers are tested against **recorded web UIs** (saved HTML/HAR of the router admin pages), so CI does not need real hardware.
