# Most do Meshtastic

*Polski · [English](../../guides/meshtastic-bridge.md) · część [Mostów](bridges.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Notatka badawcza i projekt, grudzień 2026. **Today**: radia i aplikacje Meshtastic oraz biblioteka Python `meshtastic`. **Partial**: skrypt mostu na Boxie, ręcznie, nieprzetestowany przez projekt od początku do końca. **Planned**: blok bramki MishMesh `meshtastic`. Ceny są orientacyjne; uwagi prawne to nie porada prawna.

## Dla wszystkich

**Co to daje.** Osoby z małymi radiami Meshtastic (kieszonkowe urządzenia LoRa sparowane z aplikacją w telefonie) mogą pisać do użytkowników MishMesh i dostawać odpowiedzi, a użytkownicy MishMesh mogą pisać do nich. Bez internetu, bez kont i bez żadnej firmy pośrodku.

**Jak to wygląda dla użytkownika.**

- Użytkownik MishMesh wybiera kontakt Meshtastic z książki adresowej (albo wpisuje jego ID węzła, np. `!a1b2c3d4`) i pisze krótką wiadomość.
- Użytkownik Meshtastic wysyła wiadomość prywatną do radia bramki, zaczynając od nazwy odbiorcy w MishMesh, np. `@alice.9yka do zobaczenia o 18`. Odpowiedź przychodzi jako wiadomość prywatna od bramki, z nazwą nadawcy na początku: `alice.9yka: OK`.

**Czego potrzebujesz.**

| Kto | Sprzęt | Cena orientacyjna |
|---|---|---|
| Bramka | Box (Raspberry Pi albo dowolny komputer z Linuksem) + jedna płytka ESP32 LoRa na USB, np. zestaw Seeed XIAO ESP32S3 + Wio-SX1262 albo Heltec WiFi LoRa 32 V3/V4 | płytka od 10,50 GBP do 25 EUR |
| Użytkownik Meshtastic | dowolne radio Meshtastic + darmowa aplikacja Meshtastic | od tej samej ceny |

**Pamiętaj.**

- Ok. **200 bajtów** tekstu na wiadomość (polska litera zajmuje 2 bajty). Dłuższe wiadomości z MishMesh są ucinane albo dzielone.
- Bramka czyta tekst. W Meshtastic wiadomości prywatne są szyfrowane kluczem odbiorcy (firmware 2.5 i nowsze), ale domyślny publiczny kanał `LongFast` ma klucz, który zna każdy, więc traktuj go jako publiczny.
- LoRa w UE: 869,4–869,65 MHz, 500 mW e.r.p., najwyżej 10% czasu nadawania na godzinę. Region `EU_868` w Meshtastic tego pilnuje.

## Dla osób technicznych: krok po kroku

### 1. Wgraj i ustaw radio bramki

1. Otwórz oficjalny flasher [flasher.meshtastic.org](https://flasher.meshtastic.org) w Chrome albo Edge, podłącz płytkę przez USB, wybierz płytkę i najnowszy stabilny firmware, wgraj.
2. Ustaw region **zanim** radio zacznie nadawać: w aplikacji albo z linii poleceń.

    ```bash
    pip install meshtastic
    meshtastic --port /dev/ttyUSB0 --set lora.region EU_868
    meshtastic --port /dev/ttyUSB0 --set-owner "MishMesh Gate Wro" --set-owner-short "MMG1"
    ```

3. Rola: zostaw `CLIENT` dla bramki, która ma przekazywać pakiety (zwykle stoi w dobrym miejscu); użyj `CLIENT_MUTE`, jeśli lokalna sieć ma już dość przekaźników. Nie ustawiaj `ROUTER` bez zgody lokalnej społeczności.
4. Kanały: zostaw kanał główny, którego używa lokalna społeczność. Na prywatny ruch bramki dodaj kanał dodatkowy z własnym kluczem; czytać go mogą tylko osoby, które dostały adres URL kanału albo kod QR.
5. Podłącz płytkę do Boxa przez USB. Płytka ESP32 może zamiast tego połączyć się z WiFi i udostępnić API na porcie TCP 4403 (`meshtastic --host 192.168.x.y`).

### 2. Sprawdź radio z Boxa

```bash
meshtastic --port /dev/ttyUSB0 --info          # własny numer węzła, np. !a1b2c3d4
meshtastic --port /dev/ttyUSB0 --nodes         # węzły słyszane w sieci
meshtastic --port /dev/ttyUSB0 --sendtext "test" --dest '!e5f6a7b8'
```

Agent MishMesh już wypisuje takie porty jako `serial_radios` i proponuje funkcję `gateway`, ale jeszcze ich nie obsługuje.

### 3. Uruchom skrypt mostu (partial, ręcznie)

Dopóki nie ma bloku bramki, bramka to mały program łączący radio ze stroną MishMesh. [Poradnik techniczny](gateway-implementation.md) opisuje cały potok, mapowanie adresów i szkic oparty na bibliotece Python `meshtastic`:

- odbiór: subskrypcja `meshtastic.receive.text`; pakiet ma `fromId` (`!a1b2c3d4`), `toId` i `decoded.text`;
- wysyłanie: `iface.sendText(text, destinationId="!a1b2c3d4", wantAck=True)` albo `channelIndex=1` dla kanału prywatnego;
- odpowiadaj tylko na **wiadomości prywatne** do bramki i jeden wybrany kanał; nigdy nie przekazuj całego publicznego kanału do MishMesh ani z powrotem.

Dziś nie ma jeszcze warstwy wiadomości MishMesh, do której można się podpiąć, więc taki skrypt to stanowisko testowe (np. Meshtastic ↔ MeshCore albo Meshtastic ↔ SMS na jednym Boxie), nie produkt.

### 4. Mapowanie adresów

| Meshtastic | MishMesh (propozycja, zob. poradnik techniczny) |
|---|---|
| numer węzła `!a1b2c3d4` (4 bajty) | kontakt zewnętrzny `mt:!a1b2c3d4` osiągany przez nazwaną bramkę |
| nazwa długa / krótka (dowolny tekst, nieunikalny) | tylko etykieta, nigdy dowód tożsamości |
| klucz publiczny (Curve25519, firmware 2.5+) | zapamiętywany przez bramkę przy pierwszym kontakcie; zmiana klucza = ostrzeżenie |
| tekst zaczynający się od `@alice.9yka` | nazwa odbiorcy w MishMesh |

### 5. Alternatywa: MQTT

Meshtastic potrafi też publikować kanał do brokera MQTT (uplink) i przyjmować z niego wiadomości (downlink), opcjonalnie w JSON (nie na płytkach nRF52). Bramka mogłaby mieć własny broker na Boxie. Wolimy bezpośrednie API przez port szeregowy/TCP: bez brokera, bez internetu i bez ryzyka, że kanał przez pomyłkę trafi na publiczny serwer MQTT Meshtastic.

### 6. Prawo i dobre praktyki (Polska, UE)

- Podpasmo LoRa 868 MHz jest zwolnione z pozwolenia (urządzenia bliskiego zasięgu): w Polsce rozporządzenie w sprawie urządzeń radiowych używanych bez pozwolenia radiowego (Dz.U. 2022 poz. 567, zmiana Dz.U. 2023 poz. 2567; w 2026 r. trwały prace nad nowym rozporządzeniem na podstawie Prawa komunikacji elektronicznej z 2024 r.), zgodne z Zaleceniem ERC 70-03. 869,4–869,65 MHz: 500 mW e.r.p., cykl pracy 10%. Antena o większym zysku zmniejsza dozwoloną moc nadajnika.
- Używaj płytek z oznaczeniem CE albo trzymaj moc w granicach dla anteny, której używasz.
- To nie krótkofalarstwo: bez znaku wywoławczego, szyfrowanie dozwolone, otwarte dla każdego.
- Opiekun bramki powinien opublikować, co bramka zapisuje (najlepiej nic poza licznikami), i usuwać wiadomości z kolejki po doręczeniu.

## Źródła

- Meshtastic: [konfiguracja LoRa i regiony](https://meshtastic.org/docs/configuration/radio/lora), [ustawienia radia](https://meshtastic.org/docs/overview/radio-settings/), [biblioteka Python](https://meshtastic.org/docs/development/python/library/), [MQTT](https://meshtastic.org/docs/software/integrations/mqtt/)
- Limit tekstu: [forum Meshtastic](https://meshtastic.discourse.group/t/whats-the-text-limit/11440)
- Seeed: [zestaw XIAO ESP32S3 & Wio-SX1262](https://wiki.seeedstudio.com/xiao_esp32s3_&_wio_SX1262_kit_for_meshtastic/); ceny z The Pi Hut, RobotShop, OpenELAB, TinyTronics, Hexaspot (grudzień 2026)
- [Dz.U. 2022 poz. 567](https://eli.gov.pl/eli/DU/2022/567/ogl), [Dz.U. 2023 poz. 2567](https://eli.gov.pl/eli/DU/2023/2567/ogl)
