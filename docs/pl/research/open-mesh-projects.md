# Otwarte projekty mesh i LoRa: porównanie i kandydaci do mostów

*[English](../../research/open-mesh-projects.md) · Polski*

!!! note "Status"
    Notatka badawcza, sprawdzona **13 grudnia 2026**. „Ostatnie wydanie” i „ostatni commit” pochodzą z publicznych kanałów wydań lub commitów każdego projektu z tego dnia. Licencje pochodzą z repozytoriów projektów. Projekty zmieniają się szybko: sprawdź ponownie, zanim na którymś oprzesz pracę. Obecność na tej liście nie znaczy, że projekt popiera MishMesh ani że kod MishMesh już z nim działa (zobacz kolumnę statusu w każdym [poradniku mostów](../guides/bridges.md)). Wersja angielska jest wiążąca.

## Nasza zasada: otwarci na każdy otwarty protokół

MishMesh Network jest **otwarta na każdy protokół komunikacji**, który jest:

1. **open source**: licencja zatwierdzona przez OSI dla oprogramowania, z którym się łączymy, albo otwarty protokół z co najmniej jedną otwartą implementacją, której możemy użyć;
2. **wciąż rozwijany**: wydanie albo commit w ostatnich 12 miesiącach;
3. **legalny do zmostkowania**: na przykład sieci krótkofalarskie tylko przez licencjonowanych operatorów i bez szyfrowania.

Każdy, kto chce zbudować most do innej sieci, może to zrobić. Bramka to **blok**: osobny program w dowolnym języku, opisany manifestem w [`spec/blocks/`](https://github.com/mishmesh-network/net/tree/main/spec/blocks) i uruchamiany przez agenta ([model trzonu, bloki](../../architecture/core-model.md#6-blocks)). Nowa sieć nie wymaga zmian w trzonie. Projekt opisuje, dokumentuje i dostarcza bloki tylko dla sieci spełniających trzy warunki; sieci zamknięte lub porzucone są oznaczone niżej i nie dostają oficjalnego bloku.

Jak czytać oceny:

| Ocena | Znaczenie |
|---|---|
| **most** | zalecany cel mostu; poradnik istnieje albo jest planowany |
| **kandydat** | spełnia zasadę; most albo blok mile widziany, nikt nad nim jeszcze nie pracuje |
| **klocek** | przydatny wewnątrz MishMesh (biblioteka, firmware, sprzęt), a nie osobna sieć do mostkowania |
| **warunkowo** | tylko jako opcjonalna zewnętrzna zależność instalowana przez użytkownika, bo licencja nie jest open source wg OSI |
| **obserwować** | spełnia zasadę, ale jest młody, wolno rozwijany albo niesprawdzony |
| **odradzany** | zamknięty, porzucony (ponad 12 miesięcy bez aktywności) albo to nie jest sieć |

## Polecane najpierw

1. **Meshtastic® i MeshCore**: dwie największe społeczności LoRa; poradniki już są ([Meshtastic](../guides/meshtastic-bridge.md), [MeshCore](../guides/meshcore-bridge.md)).
2. **Reticulum przez otwarte implementacje**: referencyjny stos Reticulum nie jest open source wg OSI, ale **microReticulum** (C++, Apache-2.0) i **Reticulum-rs** (Rust, MIT) są, a firmware **RNode** ma GPL-3.0. To daje wiadomości „przechowaj i przekaż” z szyfrowaniem end-to-end po LoRa bez dostarczania nieotwartego kodu.
3. **LoRa APRS i MeshCom**: aktywne krótkofalarskie sieci LoRa, mocne w Polsce, Austrii i Niemczech; naturalny most dla licencjonowanych operatorów obok [mostu DMR](../guides/dmr-bridge.md).
4. **Wieloprotokołowy sprzęt LoRa**: **Meshpoint** (Raspberry Pi + koncentrator SX1302/SX1303, słyszy jednocześnie Meshtastic i MeshCore) i **LunarCore** (jeden firmware ESP32-S3 dla MeshCore, Meshtastic i RNode/KISS) pasują do Gate na Anchorze.
5. **Poza LoRa**: **Bitchat** (mesh Bluetooth + Nostr, domena publiczna), **Briar**, **Delta Chat** (czat przez e-mail, dowolny serwer poczty, także na wyspie), **qaul** i **Berty** (telefon do telefonu przez Wi-Fi/Bluetooth); **AREDN** dla krótkofalowców; **ChirpStack** dla czujników LoRaWAN.

## A. Firmware i biblioteki mesh LoRa na płytki rozwojowe

| Projekt | Co to jest | Płytki | Licencja | Ostatnie wydanie / commit | Aktywność | Ocena |
|---|---|---|---|---|---|---|
| [Meshtastic®](https://meshtastic.org/) ([firmware](https://github.com/meshtastic/firmware)) | wiadomości po mesh LoRa, każdy węzeł domyślnie przekazuje | ESP32, ESP32-S3, nRF52840, RP2040 | GPL-3.0 (firmware i aplikacje) | 2.8.3 alpha, 30.11.2026 | bardzo aktywny | **most** |
| [MeshCore](https://meshcore.io/) ([repo](https://github.com/meshcore-dev/MeshCore)) | mesh LoRa z osobnymi przekaźnikami i serwerami pokojów | ESP32, nRF52, RP2040, STM32 | MIT (firmware). Kod oficjalnej aplikacji na telefon nie jest opublikowany. | 1.19.0, 3.12.2026 | bardzo aktywny | **most** |
| Firmware społeczności MeshCore (ok. 40 forków na [MeshCore Ninja](https://meshcore.ninja/firmwares/), np. ZephCore, LusoFW, MeshCoreTel, Wadamesh) | wersje regionalne, interfejsy dotykowe, przekaźniki z MQTT, port na Zephyr | wiele | głównie forki MIT; kilka tylko z dostępnym kodem albo zamkniętych | większość aktualizowana w ostatnim miesiącu | bardzo aktywne | ten sam protokół co MeshCore: obsługuje je most MeshCore |
| [RNode firmware](https://github.com/markqvist/RNode_Firmware) | zmienia płytkę LoRa w interfejs radiowy Reticulum | ESP32, nRF52, wiele płytek LoRa | GPL-3.0 | 1.86, 24.04.2026 | aktywny | **klocek** (łącze LoRa dla Reticulum) |
| [RNode firmware CE](https://github.com/liberatedsystems/RNode_Firmware_CE) | wydanie społecznościowe RNode z większą liczbą płytek | jw. | GPL-3.0 | wydanie 1.75, 20.07.2025; commit 17.02.2026 | wolny | **obserwować** |
| [microReticulum](https://github.com/attermann/microReticulum) | stos Reticulum w C++ na mikrokontrolery i Linuksa | ESP32, nRF52, natywnie | Apache-2.0 | brak wydań; commit 11.11.2026 | aktywny | **kandydat** (otwarta droga do Reticulum) |
| [Reticulum-rs](https://github.com/BeechatNetworkSystemsLtd/Reticulum-rs) | Reticulum w Ruście | Linux, embedded | MIT | brak wydań; commit 11.11.2026 | aktywny | **kandydat** (otwarta droga do Reticulum) |
| [LunarCore](https://github.com/STCisGOOD/LunarCore) | jeden firmware mówiący MeshCore, Meshtastic i RNode/KISS | ESP32-S3 | MIT | brak wydań; commit 6.02.2026 | mały, jeden autor | **obserwować** (wieloprotokołowe radio Gate) |
| [Meshpoint](https://github.com/KMX415/meshpoint) | stacja bazowa LoRa: pasywny odbiór wielu kanałów, panel, nadawanie | Raspberry Pi + koncentrator SX1302/SX1303 | AGPL-3.0 | 0.8.0; commit 24.11.2026 | aktywny | **klocek** (sprzęt Gate na Anchorze) |
| [LoRaMesher](https://github.com/LoRaMesher/LoRaMesher) | biblioteka C++ do budowy aplikacji mesh LoRa | ESP32 (radia RadioLib) | MIT | commit 11.12.2026 | aktywny | **klocek** (własny blok łącza LoRa, badania) |
| [LoRa APRS iGate / Tracker (CA2RXU)](https://github.com/richonguzman/LoRa_APRS_iGate) | APRS po LoRa 433 MHz, iGate i digipeatery | płytki ESP32 LoRa (TTGO, Heltec, T-Beam) | GPL-3.0 | V4.0.4, 14.10.2026 | bardzo aktywny | **kandydat** (tylko licencjonowani krótkofalowcy) |
| [MeshCom 4](https://github.com/icssw-org/MeshCom-Firmware) | krótkofalarski mesh LoRa: tekst, pozycja, telemetria (OE/DL) | płytki ESP32, nRF52 LoRa | MIT | v4.41a, 6.12.2026 | bardzo aktywny | **kandydat** (tylko licencjonowani krótkofalowcy) |
| [ClusterDuck Protocol](https://github.com/ClusterDuck-Protocol/ClusterDuck-Protocol) | mesh LoRa do reagowania na katastrofy (Project OWL) | ESP32 | Apache-2.0 | wydanie v1.0 w 2020; commit 28.04.2026 | wolny | **obserwować** |
| [ChirpStack](https://github.com/chirpstack/chirpstack) | serwer sieci LoRaWAN (gwiazda, nie mesh) | bramki + dowolne urządzenia LoRaWAN | MIT | v4.20.2, 26.11.2026 | bardzo aktywny | **kandydat** (dane z czujników, nie czat) |
| [The Things Stack](https://github.com/TheThingsNetwork/lorawan-stack) | serwer LoRaWAN za The Things Network | jw. | Apache-2.0 | v3.37.0, 4.11.2026 | bardzo aktywny | **kandydat** (dane z czujników) |
| [Disaster.radio](https://github.com/sudomesh/disaster-radio) | wczesny czat mesh LoRa na ESP32 | ESP32 | GPL-3.0 | jeden commit porządkowy 05.2026, wcześniej 2022 | uśpiony | **odradzany** |
| Ripple (późniejszego autora MeshCore) | wcześniejszy firmware LoRa | ESP32 | nie opublikowany jako open source | historyczny | zakończony | **odradzany** |
| Pycom Pymesh | mesh LoRa w stylu IPv6 dla płytek Pycom | Pycom | zarchiwizowany | zarchiwizowany | zakończony | **odradzany** |
| goTenna, Beartooth | komercyjne radia i aplikacje | własne urządzenia | zamknięte | | | **odradzany** (zamknięty) |
| [OSHI](https://oshi-messenger.com/) | komunikator mesh na telefony z opcjonalnym węzłem LoRa | iOS, Android | rdzeń MIT, aplikacja nieopublikowana | | | **odradzany**, dopóki aplikacja nie będzie otwarta |

## B. Ekosystem Reticulum (uczciwie o licencjach)

Reticulum to mocny projekt (szyfrowanie end-to-end, „przechowaj i przekaż”, działa po LoRa, łączach szeregowych, packet radio i IP), ale referencyjny stos **nie jest open source wg OSI**. MishMesh nie zawiera ani nie reimplementuje kodu Reticulum; może używać niezmienionego `rnsd` jako opcjonalnej zależności instalowanej przez użytkownika (zobacz [powiązane projekty](../../related-projects.md)).

| Projekt | Co to jest | Licencja | Ostatnie wydanie | Ocena |
|---|---|---|---|---|
| [Reticulum (RNS)](https://reticulum.network/) | stos referencyjny | Reticulum License (styl MIT plus ograniczenia użycia; nie OSI) | 1.6.2, 2.12.2026 (GitHub to kopia lustrzana) | **warunkowo** |
| [LXMF](https://github.com/markqvist/LXMF) | format i transport wiadomości na Reticulum | Reticulum License | 12.2026 | **warunkowo** |
| [Nomad Network](https://github.com/markqvist/NomadNet) | komunikator terminalowy i strony na Reticulum | GPL-3.0 | 1.5.2, 2.12.2026 | **kandydat** (strona aplikacji) |
| [Sideband](https://github.com/markqvist/Sideband) | aplikacja LXMF na Androida, Linuksa, macOS | CC BY-NC-SA 4.0 (niekomercyjna, nie OSI) | 2.3.2, 2.12.2026 | **warunkowo** (użytkownik może zainstalować; my jej nie dostarczamy) |
| [MeshChat](https://github.com/liamcottle/reticulum-meshchat) | klient LXMF w przeglądarce i na komputer | MIT | v2.4.0, 6.07.2026 | **kandydat** |
| [Columba](https://github.com/torlando-tech/columba) | Android: wiadomości LXMF i rozmowy głosowe LXST | MPL-2.0 | v2.4.12-beta, 11.12.2026 | **kandydat** |

## C. Inne media: Wi-Fi, IP, Bluetooth, telefony

| Projekt | Medium | Co to jest | Licencja | Ostatnie wydanie / commit | Ocena |
|---|---|---|---|---|---|
| [B.A.T.M.A.N. advanced](https://www.open-mesh.org/) | Wi-Fi / Ethernet | routing mesh warstwy 2 w jądrze Linuksa | GPL-2.0 | w każdym wydaniu jądra | **klocek** (trzon wyspy) |
| [Babel (babeld)](https://github.com/jech/babeld) | IP | routing mesh wektora odległości (RFC 8966) | MIT | commit 11.11.2026 | **obserwować** (alternatywny routing) |
| [Freifunk Gluon](https://github.com/freifunk-gluon/gluon) | Wi-Fi | firmware routerów społeczności Freifunk | BSD-2-Clause i inne | v2026.1-rc1, 9.11.2026 | **kandydat** (most między społecznościami) |
| [LibreMesh](https://libremesh.org/) | Wi-Fi | firmware OpenWrt dla sieci społecznościowych | AGPL-3.0 | commit 10.12.2026 | **kandydat** |
| [AREDN](https://www.arednmesh.org/) | Wi-Fi na pasmach amatorskich | krótkofalarska sieć danych | GPL (zobacz pliki licencji w repozytorium) | 4.26.10.0, 29.10.2026 | **kandydat** (tylko krótkofalowcy) |
| [Yggdrasil](https://yggdrasil-network.github.io/) | nakładka IP | szyfrowany mesh IPv6, adres z klucza | LGPL-3.0 z wyjątkiem linkowania | 0.5.15, 24.10.2026 | **klocek** (trzon globalny) |
| [CJDNS](https://github.com/cjdelisle/cjdns) | nakładka IP | szyfrowany mesh IPv6 | GPL-3.0 | v22.4, 20.11.2026 | **kandydat** (peering) |
| [Bitchat](https://github.com/permissionlesstech/bitchat) | mesh Bluetooth LE + Nostr | czat telefon–telefon bez kont | Unlicense (domena publiczna) | 2.2.2, 13.12.2026 | **kandydat** |
| [Briar](https://briarproject.org/) | Bluetooth, Wi-Fi, Tor | komunikator peer-to-peer | GPL-3.0 | Android 1.5.17, 03.2026 (dane ze sklepu) | **kandydat** |
| [Berty](https://github.com/berty/berty) | Bluetooth, lokalne Wi-Fi, internet | komunikator peer-to-peer na IPFS/Wesh | Apache-2.0 / MIT | v2.472.2, 16.11.2026 | **kandydat** |
| [qaul](https://github.com/qaul/qaul.net) | Wi-Fi, Bluetooth, internet | komunikator peer-to-peer offline | AGPL-3.0 | 2.0.0-rc.9, 25.10.2026 | **kandydat** |
| [Delta Chat](https://delta.chat/) ([rdzeń](https://github.com/chatmail/core)) | e-mail (IMAP/SMTP) | czat z szyfrowaniem end-to-end przez dowolny serwer poczty | MPL-2.0 (rdzeń) | v2.69.0, 10.11.2026 | **kandydat** (wystarczy serwer poczty na wyspie) |
| [Cwtch](https://cwtch.im/) | Tor | komunikator chroniący metadane | MIT | 1.17.2, 10.2026 (serwis zewnętrzny, niepotwierdzone) | **obserwować** |
| [Veilid](https://veilid.com/) | IP | framework aplikacji peer-to-peer | MPL-2.0 | v0.5.8, 1.11.2026 | **obserwować** |
| [Nostr](https://github.com/nostr-protocol/nips) | przekaźniki w internecie | protokół podpisanych zdarzeń, wiele klientów i przekaźników | protokół publiczny; większość oprogramowania MIT | ciągle | **kandydat** (przekaźnik na wyspie) |
| [Matrix](https://matrix.org/) | internet, federacja | zdecentralizowany standard czatu z mostami | specyfikacja Apache-2.0; serwery AGPL/Apache | ciągle | **kandydat** |
| [I2P](https://geti2p.net/) | nakładka IP | anonimowa sieć nakładkowa | różne otwarte licencje | ciągle | **obserwować** |
| Secure Scuttlebutt ([Manyverse](https://gitlab.com/staltz/manyverse)) | Wi-Fi, internet | sieć społecznościowa offline-first | MPL-2.0 | ostatnie wydanie 07.2024 | **odradzany** (nieaktywny) |
| [Serval](https://github.com/servalproject/serval-dna) | Wi-Fi | rozmowy i wiadomości mesh na telefonach | GPL-2.0 | ostatni commit 06.2022 | **odradzany** (porzucony) |
| [Haven](https://github.com/guardianproject/haven) | czujniki telefonu | aplikacja alarmowa, to nie sieć | GPL-3.0 | ostatni commit 10.2022 | **odradzany** |

## D. Krótkofalarstwo (tylko licencjonowani operatorzy, bez szyfrowania)

| Projekt | Co to jest | Licencja | Ostatnie wydanie / commit | Ocena |
|---|---|---|---|---|
| [Direwolf](https://github.com/wb2osz/direwolf) | programowy TNC: APRS, packet AX.25, iGate | GPL-2.0 | commit 19.05.2026 | **most** (bramka APRS, zobacz [most DMR](../guides/dmr-bridge.md)) |
| [Pat](https://github.com/la5nta/pat) | otwarty klient poczty Winlink | MIT | v1.1.0, 6.12.2026 | **kandydat** (serwery Winlink i modem VARA są zamknięte; używać otwartych trybów, np. ARDOP lub AX.25) |
| [FreeDV](https://github.com/drowe67/freedv-gui) | otwarty cyfrowy głos na KF | LGPL-2.1 | v2.4.1, 31.10.2026 | **obserwować** (głos, nie wiadomości) |
| [JS8Call](https://github.com/js8call/js8call) | wiadomości tekstowe na KF | GPL-3.0 | wydanie 2.3.1, 28.06.2025; commit 5.12.2025 | **obserwować** (17 miesięcy bez wydania) |
| VARA | modem KF/UKF używany przez Winlink | zamknięty | | **odradzany** (zamknięty) |

## Jak zaproponować nowy most

1. Sprawdź zasadę powyżej i dodaj projekt do tej strony w pull requeście, z datą sprawdzenia.
2. Otwórz dyskusję w [GitHub Discussions](https://github.com/mishmesh-network/net/discussions): co most przenosi (tekst, pozycja, telemetria, głos) i gdzie kończy się szyfrowanie end-to-end.
3. Napisz manifest bloku obok [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json) i postępuj według potoku z [Budowy bramki](../guides/gateway-implementation.md).

Nazwy użyte na tej stronie należą do ich właścicieli; informacje o znakach towarowych są w [powiązanych projektach](../../related-projects.md). LoRa® jest znakiem towarowym Semtech Corporation. Meshtastic® jest zarejestrowanym znakiem towarowym Meshtastic LLC.
