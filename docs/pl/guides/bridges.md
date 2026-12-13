# Mosty: wiadomości między MishMesh, Meshtastic, MeshCore i SMS

*Polski · [English](../../guides/bridges.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Notatka badawcza i projekt, grudzień 2026. Oznaczenia: **today** = działa już teraz na istniejących narzędziach innych projektów, poza kodem MishMesh; **partial** = możliwe z ręcznymi krokami, nieprzetestowane przez projekt od początku do końca; **planned** = zaprojektowane, niezaimplementowane w [mishmesh-network/net](https://github.com/mishmesh-network/net). Ceny są orientacyjnymi cenami detalicznymi z grudnia 2026, bez wysyłki; sprawdź przed zakupem. Uwagi prawne to podsumowanie inżynierskie, nie porada prawna.

MishMesh to sieć, którą ludzie mają na własność wspólnie: bez firmy pośrodku, bez śledzenia, za darmo. Wiele osób używa już innych sieci społecznościowych, głównie małych radiówek LoRa z **Meshtastic** albo **MeshCore**, a prawie każdy ma telefon, który odbiera **SMS-y**. **Most** (w MishMesh: **Gate**, węzeł z funkcją `gateway`) przenosi wiadomość z jednej sieci do drugiej, więc nikt nie musi wybierać jednej.

Ta strona to mapa. Każdy kierunek ma osobny poradnik: prostą część dla wszystkich i część krok po kroku dla osób technicznych.

| Poradnik | Komu pomaga | Najtańszy sprzęt w bramce | Status |
|---|---|---|---|
| [Most do Meshtastic](meshtastic-bridge.md) | użytkownicy MishMesh ↔ osoby z radiami Meshtastic | jedna płytka ESP32 + SX1262 LoRa, od ok. 11 GBP / 15 EUR | strona Meshtastic today, bramka MishMesh planned |
| [Most do MeshCore](meshcore-bridge.md) | użytkownicy MishMesh ↔ osoby z radiami MeshCore | ta sama płytka z firmware MeshCore companion | strona MeshCore today, bramka MishMesh planned (jest szkic manifestu bloku) |
| [Most SMS](sms-bridge.md) | użytkownicy MishMesh ↔ dowolny telefon komórkowy | dowolny nieużywany telefon z Androidem i kartą SIM albo modem SIMCom A7670E | narzędzia na telefon i modem today, bramka MishMesh planned |
| [Budowa bramki (technicznie)](gateway-implementation.md) | programiści i opiekunowie węzłów | | projekt planowanych bloków bramek |
| [Most DMR](dmr-bridge.md) | licencjonowani krótkofalowcy | brak (APRS-IS) albo hotspot MMDVM | partial |
| [Inne otwarte sieci](../research/open-mesh-projects.md) | użytkownicy Reticulum, LoRa APRS, MeshCom, LoRaWAN, Bitchat, Briar, Delta Chat i innych | zależy od sieci | kandydaci, blok mostu mile widziany |

Meshtastic i MeshCore to dopiero początek. MishMesh jest **otwarta na każdy protokół komunikacji, który jest open source i wciąż rozwijany**: bramka to wtyczkowy blok, więc każdy może dodać most do innej sieci bez zmian w trzonie. Kandydaci, ich licencje i aktywność: [porównanie otwartych projektów mesh i LoRa](../research/open-mesh-projects.md).

## Jak idzie wiadomość przez most

```text
użytkownik MishMesh ──► Box / wyspa ──► Gate (Box z blokiem bramki)
                                         ├─ płytka Meshtastic (USB/WiFi) ──► LoRa 868 MHz ──► użytkownicy Meshtastic
                                         ├─ MeshCore companion (USB/BLE) ──► LoRa 868 MHz ──► użytkownicy MeshCore
                                         └─ telefon albo modem GSM (SIM) ──► operator ──────► dowolny telefon (SMS)
```

Jedna bramka może mieć kilka bloków, więc może też przekazywać wiadomości **między** Meshtastic a MeshCore, które w eterze się nie rozumieją (inne protokoły).

## Co trzeba wiedzieć na początek

- **Prywatność kończy się w bramce.** MishMesh szyfruje wiadomości end-to-end wewnątrz sieci. Bramka musi przeczytać tekst, żeby go przetłumaczyć, potem szyfruje go ponownie metodą drugiej sieci (Meshtastic, MeshCore) albo wysyła otwartym tekstem (SMS). Korzystaj z bramki, której ufasz, najlepiej własnej, i nigdy nie wysyłaj tajemnic SMS-em.
- **Wiadomości robią się krótkie.** Meshtastic mieści ok. 200 bajtów tekstu, MeshCore 160 bajtów, jeden SMS 160 zwykłych znaków łacińskich albo tylko 70, gdy w tekście są polskie litery (ą, ę, ł...).
- **LoRa jest wolna i wspólna.** W UE podpasmo 869,4–869,65 MHz pozwala na 500 mW e.r.p. i najwyżej 10% czasu nadawania na urządzenie. Bramka nie może zalewać sieci LoRa ruchem z ruchliwej sieci.
- **SMS nie jest wolny od firm.** Zawsze przechodzi przez operatora, który widzi treść i oba numery, a w Polsce każda karta SIM jest zarejestrowana na osobę. SMS to most do ludzi spoza MishMesh, nie część prywatnej sieci.

## Najtańszy sprzęt w skrócie

| Urządzenie | Do czego | Cena orientacyjna (XII 2026) |
|---|---|---|
| Zestaw Seeed XIAO ESP32S3 + Wio-SX1262 (bez ekranu) | radio Meshtastic albo MeshCore dla bramki lub osoby | 10,50 GBP (The Pi Hut), 12,60 USD (RobotShop) |
| Heltec WiFi LoRa 32 V3 (ESP32-S3, SX1262, OLED) | to samo, z ekranem | ok. 25 EUR (OpenELAB) |
| Heltec WiFi LoRa 32 V4 | to samo, nowszy, wejście solarne, większa moc | 19,50–25 EUR (TinyTronics, Hexaspot) |
| Dowolny nieużywany telefon z Androidem + SIM | bramka SMS z aplikacją open source | własny telefon: 0 zł |
| SIMCom A7670E (LTE Cat-1 z powrotem do 2G) | modem SMS dla Boxa | sam moduł ok. 5,50 USD (LCSC), nakładka HAT na Raspberry Pi ok. 149 zł |
| Raspberry Pi albo dowolny komputer z Linuksem | Box, na którym działa bramka | to, co już masz |

Używaj anteny na 868 MHz i nigdy nie włączaj płytki LoRa bez anteny. Zasada to „dowolny sprzęt": płytka ESP32 LoRa, telefon czy Pi, które już masz, sprawdzą się tak samo jak nowe.

## Co działa dziś, co częściowo, co jest planowane

| Element | Status | Gdzie |
|---|---|---|
| Radia Meshtastic i MeshCore, aplikacje, flashery w przeglądarce | today | projekty źródłowe |
| Biblioteki Python do obu radiów (`meshtastic`, `meshcore`) | today | projekty źródłowe |
| Mosty innych autorów Meshtastic ↔ MeshCore (MTMC Bridge, MESH-API) | today, nietestowane przez projekt | inni autorzy |
| SMS z Linuksa (ModemManager, Gammu) albo z telefonu z Androidem (SMS Gateway for Android) | today | inni autorzy |
| Most na Boxie z ręcznie napisanym skryptem | partial | [poradnik techniczny](gateway-implementation.md) |
| Agent MishMesh wykrywa radia USB i proponuje funkcję `gateway` | partial (tylko wykrywanie) | `agent/internal/caps` |
| Blok bramki `meshcore-companion` | planned (tylko manifest, brak programu `mm-block-meshcore`) | [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json) |
| Bloki bramek Meshtastic i SMS, warstwa wiadomości MishMesh, książka adresowa kontaktów z innych sieci | planned | [tabela bramek](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md), [ROADMAP](https://github.com/mishmesh-network/net/blob/main/ROADMAP.md) |
| Wpisy płytek Meshtastic i MeshCore we flasherze MishMesh | planned (wpisy są, wyłączone do czasu testu na sprzęcie) | `provisioning/web/firmware/manifest.json` |

Sprawdziłeś coś z tych poradników? Wpisz wynik na stronie wiki [Testy w terenie](https://github.com/mishmesh-network/net/wiki/PL-Testy-w-terenie) albo na Discordzie, żeby wiersze mogły przejść z partial na today.
