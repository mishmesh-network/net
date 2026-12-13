# Szybki start dla osób technicznych

*Polski · [English](../../guides/quick-start.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Pre-alpha, grudzień 2026 (MM OS v0.0.5). Oznaczenia: **today** = działa na wydanym oprogramowaniu; **partial** = działa, ale z ręcznymi krokami lub tylko w laboratorium; **planned** = zaprojektowane, niezaimplementowane. Nic tu nie jest obietnicą, że działa każde urządzenie: najpierw sprawdź [platformy sprzętowe MM OS](../../guides/platforms.md) i [sprzęt](../../guides/hardware.md) (EN).

MishMesh jest prywatny z założenia, nie kontroluje go żadna firma, jest darmowy i należy do ludzi, którzy go utrzymują. Węzeł buduje się z **dowolnego nieużywanego sprzętu**, który spełnia wymagania: routera, małego komputera, laptopa, telefonu, radia LoRa. Poradnik zakłada swobodę w Linuksie, `iw`, `ip` i WireGuardzie. Pojęcia: [słownik](../../glossary.md); model: [core model](../../architecture/core-model.md) (EN).

## 1. Kombinacje sprzętu

| Kombinacja | Element / funkcje | Co daje | Status |
|---|---|---|---|
| Dowolny router (Spot) + Box (Pi 3/4/5/Zero 2 W, PC lub laptop x86-64, SBC) na porcie LAN | **Node**; Spot: `ap`, Box: `manager` | Tożsamość `mm-xxxx`, panel `http://mm.local`, login routera zapisany zaszyfrowany na Boksie. Rekonfiguracja routera wymaga sterownika; do czasu jego powstania panel pokazuje 5 kroków ręcznych | partial |
| Box z chipem Wi-Fi obsługującym AP, bez routera | Box: `manager` + `ap` | Własna sieć `MM-xxxx` (NetworkManager shared, 10.42.0.0/24, NAT do uplinku) | today |
| Box z Wi-Fi w zasięgu innego węzła | Box: `manager` + łącze (STA) | Dołącza do `MM-xxxx` sąsiada jako klient (uplink) | today |
| 2+ Boksy, każdy z radiem 802.11s (mt76 MT7612U/MT7921AU, ath9k/ath10k/ath11k) | **Island**; `mesh` | Jeden segment L2 batman-adv, samonaprawiający się, w pełni offline | partial (lab, ręcznie) |
| Dwa Boksy z internetem, po jednym na wyspę | **Bridge**; `bridge` | Tunel WireGuard + Yggdrasil: wyspy widzą się w 200::/7 | partial (lab, ręcznie) |
| Box + para anten 5 GHz PtP (NanoStation, SXT, LiteBeam) w trybie mostu L2 | **Bridge** radiowy, 5–15 km | batman-adv przez łącze PtP | planned |
| Box + płytka LoRa z RNode (Heltec V3/V4, T-Beam, RAK4631) po USB | **Anchor** (przy dobrym położeniu); `bridge` | Reticulum/LXMF po LoRa między wyspami, niezmodyfikowany `rnsd` | partial (ręcznie, nie w obrazie) |
| Box + radio Meshtastic lub MeshCore (BLE/USB) | **Gate**; `gateway` | Wiadomości między sieciami LoRa a MishMesh | planned |
| Router z OpenWrt lub router podróżny (GL.iNet MT3000, BPI-R3/R4) | Box Lite / węzeł natywny | Jedno urządzenie: `manager` + `ap` + mesh | planned (feed pusty) |
| Dowolny nieużywany telefon z Androidem | Phone Gate / Spot / Box | Sterownik radia, hotspot lub zamiennik Boksa | planned (brak aplikacji) |
| Dowolny Box z MM OS + prywatna sieć ZeroTier | zdalny `manager` | Operator otwiera panel z dowolnego miejsca | today |

Wymagania twarde dla Boksa: CPU 64-bit lub ARMv7, 512 MB RAM (zalecane 1 GB), 4 GB pamięci, Ethernet lub chip Wi-Fi z trybem AP. 802.11s wymaga mt76 lub ath9k/10k/11k; większość chipów Realtek i Broadcom (w tym wbudowane Wi-Fi Raspberry Pi) nie obsługuje mesh.

## 2. Node (Spot + Box), ok. 10 minut

**Potrzebne:** router z wolnym portem LAN, Pi (lub dowolna maszyna x86-64), karta microSD/pendrive ≥ 8 GB, kabel Ethernet.

```bash
# Obraz: https://flash.mishmesh.network albo GitHub Releases
wget https://github.com/mishmesh-network/net/releases/latest/download/SHA256SUMS
# pobierz mm-os-<wersja>-rpi-arm64.img.xz (lub -x86-amd64) z wydania, potem:
sha256sum -c --ignore-missing SHA256SUMS
xzcat mm-os-*-rpi-arm64.img.xz | sudo dd of=/dev/sdX bs=4M conv=fsync status=progress
```

1. Opcjonalnie przed pierwszym startem: ustaw `wifi_country = PL` w `mm.conf` na partycji `bootfs`. Dostęp przez shell na Pi: włącz SSH w „OS customisation” Raspberry Pi Imager zamiast `dd`; domyślnie SSH jest wyłączone, a root zablokowany.
2. Podłącz Box kablem do routera, włącz zasilanie, odczekaj ok. 2 min, otwórz `http://mm.local` (albo IP `mm-xxxx` z listy DHCP routera).
3. Ustaw hasło panelu w ciągu 60 minut od włączenia, potem wpisz adres, użytkownika i hasło routera.

**Weryfikacja:** `curl -s http://mm.local/api/status` zwraca JSON z ID węzła; panel pokazuje „Router configured” albo listę kroków ręcznych. Na konsoli: `mm-agent status`.

## 3. Island (2+ Boksy), ręcznie, tylko do restartu

**Potrzebne:** dwa lub więcej węzłów z kroku 2 z ustawionym krajem Wi-Fi, każdy z adapterem USB obsługującym 802.11s (`iw list | grep -A10 "Supported interface modes" | grep "mesh point"`), dostęp przez shell. Do testu na biurku batman-adv działa też na zapasowym porcie Ethernet zamiast radia.

Na każdym Boksie (`wlan1` = adapter mesh, `N` = 1, 2, 3…):

```bash
sudo nmcli device set wlan1 managed no
sudo iw dev wlan1 del; sudo iw phy phy1 interface add mesh0 type mp   # phy z `iw dev`
sudo ip link set mesh0 mtu 1532 up
sudo iw dev mesh0 mesh join mm-island-a freq 5180                      # ten sam ID i kanał na wszystkich
sudo modprobe batman-adv
sudo batctl meshif bat0 interface add mesh0      # albo: ... add eth1  (test po kablu)
sudo nmcli device set bat0 managed no; sudo ip link set bat0 up
sudo ip addr add 10.99.0.N/24 dev bat0
```

**Weryfikacja:** `sudo batctl meshif bat0 neighbors` pokazuje pozostałe Boksy; `sudo batctl meshif bat0 originators` pokazuje wszystkie; `ping 10.99.0.2` działa; po odłączeniu jednego Boksa ruch przełącza się w ok. 40 s.

Ograniczenia dziś: łącze 802.11s jest otwarte (bez SAE); polecenia nie przetrwają restartu; podsieci klientów wymagają tras statycznych. Szyfrowanie, trwałość i rozgłaszanie tras przez `mm-agent` (profil `mm-mesh`) są planowane. Wartości referencyjne: [`mesh/README.md`](https://github.com/mishmesh-network/net/blob/main/mesh/README.md).

## 4. Bridge między wyspami, ręcznie

**Potrzebne:** po jednym Boksie w każdej wyspie (z kroku 3), internet po obu stronach, jedna strona osiągalna na UDP 51820 (druga może być za NAT).

```bash
sudo apt install wireguard-tools
wg genkey | sudo tee /etc/wireguard/wg0.key | wg pubkey          # wymień klucze publiczne
sudo ip link add wg0 type wireguard
sudo wg set wg0 listen-port 51820 private-key /etc/wireguard/wg0.key
sudo ip addr add 10.200.0.1/30 dev wg0 && sudo ip link set wg0 up  # .2 po drugiej stronie
# strona osiągalna (A):  sudo wg set wg0 peer <B_PUB> allowed-ips 10.200.0.2/32
# strona dzwoniąca (B):  sudo wg set wg0 peer <A_PUB> endpoint <A_IP>:51820 persistent-keepalive 25 allowed-ips 10.200.0.1/32
```

Następnie Yggdrasil (zainstalowany, wyłączony) na każdym Boksie obu wysp: `sudo yggdrasil -genconf | sudo tee /etc/yggdrasil/yggdrasil.conf`, ustaw regex `MulticastInterfaces` na `^bat0$`; na moście A dodaj `Listen: ["tcp://10.200.0.1:12345"]`, na moście B `Peers: ["tcp://10.200.0.1:12345"]`; `sudo systemctl enable --now yggdrasil`.

**Weryfikacja:** `sudo wg show` pokazuje świeży handshake; `ping 10.200.0.2`; `sudo yggdrasilctl getPeers`; `sudo yggdrasilctl getSelf` (adres 200::/7 węzła); z Boksa w wyspie A `ping <200:… Boksa w wyspie B>`.

Ruch Yggdrasil jest szyfrowany end-to-end. Trwałość i automatyczny peering są planowane.

## 5. Łącze LoRa (Reticulum, opcjonalnie)

```bash
pipx install rns                 # oficjalna, niezmodyfikowana dystrybucja; MishMesh nie zawiera kodu Reticulum
rnodeconf --autoinstall          # wgranie firmware RNode na płytkę LoRa
```

Dodaj do `~/.reticulum/config` (częstotliwość i moc muszą być legalne w Twoim kraju; przykład to podpasmo UE 869,4–869,65 MHz):

```ini
[interfaces]
  [[Island]]
    type = AutoInterface
    devices = bat0
  [[RNode LoRa]]
    type = RNodeInterface
    port = /dev/ttyACM0
    frequency = 869525000
    bandwidth = 125000
    txpower = 14
    spreadingfactor = 8
    codingrate = 5
```

Uruchom `rnsd`; **weryfikacja:** `rnstatus` po obu stronach (interfejs aktywny, widać ogłoszenia drugiej strony).

## Dalej

Zgłoś swój router lub adapter ([router report](https://github.com/mishmesh-network/net/issues/new?template=router_report.yml), [hardware report](https://github.com/mishmesh-network/net/issues/new?template=hardware_report.yml)); pełny poradnik panelu: [Set up a node](../../guides/install-node.md); scenariusze S1–S15: [deployment scenarios](../../architecture/deployment-scenarios.md); odtworzenie kroków 3 i 4 w laboratorium: [`lab/tests`](https://github.com/mishmesh-network/net/tree/main/lab/tests) (`test_s3_island.py`, `test_s4_bridge.py`). Licencja Reticulum: [Reticulum in MishMesh](../../architecture/reticulum.md).
