# Most do MeshCore

*Polski · [English](../../guides/meshcore-bridge.md) · część [Mostów](bridges.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Notatka badawcza i projekt, grudzień 2026. **Today**: radia i aplikacje MeshCore oraz biblioteka Python `meshcore`. **Partial**: skrypt mostu na Boxie, ręcznie, nieprzetestowany przez projekt od początku do końca. **Planned**: blok bramki MishMesh `meshcore-companion`; jego manifest jest w [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json), programu `mm-block-meshcore` jeszcze nie ma. Ceny są orientacyjne; uwagi prawne to nie porada prawna.

## Dla wszystkich

**Co to daje.** MeshCore to inna sieć LoRa mesh, ceniona za stałe przekaźniki (repeatery) i oszczędne korzystanie z eteru. Dzięki mostowi osoby w sieci MeshCore i użytkownicy MishMesh mogą do siebie pisać, bez internetu i bez żadnej firmy pośrodku.

**Jak to wygląda dla użytkownika.**

- W aplikacji MeshCore bramka wygląda jak zwykły kontakt, np. `MishMesh Gate Wro`. Użytkownik MeshCore pisze do niej `@alice.9yka do zobaczenia o 18`.
- Użytkownik MishMesh widzi wiadomość od kontaktu MeshCore i odpowiada; użytkownik MeshCore dostaje od bramki `alice.9yka: OK`.

**Czego potrzebujesz.**

| Kto | Sprzęt | Cena orientacyjna |
|---|---|---|
| Bramka | Box (Raspberry Pi albo dowolny komputer z Linuksem) + jedna płytka LoRa z firmware MeshCore **companion** na USB (albo Bluetooth): zestaw Seeed XIAO ESP32S3 + Wio-SX1262, Heltec V3/V4, RAK4631 | płytka od 10,50 GBP do 25 EUR |
| Użytkownik MeshCore | dowolne radio MeshCore companion + aplikacja MeshCore | od tej samej ceny |
| Opcjonalnie | jeden **repeater** MeshCore wysoko, żeby powiększyć lokalną sieć | druga płytka + antena zewnętrzna |

**Pamiętaj.**

- **160 bajtów** tekstu na wiadomość (kod MeshCore: `MAX_TEXT_LEN = 10 × 16`). Polska litera zajmuje 2 bajty.
- Bramka czyta tekst. MeshCore szyfruje wiadomości prywatne między dwoma kluczami; wiadomości na kanale może czytać każdy, kto ma klucz kanału, a klucz kanału publicznego jest powszechnie znany.
- Radio companion obsługuje **jednego** klienta naraz: gdy używa go bramka, nikt nie podłączy do tej samej płytki aplikacji w telefonie.
- MeshCore i Meshtastic nie rozumieją się w eterze. Bramka z oboma blokami może przekazywać wiadomości między nimi.

## Dla osób technicznych: krok po kroku

### 1. Wgraj firmware companion

1. Otwórz oficjalny flasher MeshCore w przeglądarce (link na [meshcore.io](https://meshcore.io) i w [README MeshCore](https://github.com/meshcore-dev/MeshCore)), wybierz płytkę i firmware **Companion**: **USB** dla bramki na kablu (zalecane), **BLE**, jeśli płytka musi stać z dala od Boxa. Wersje Repeater i Room Server służą do czego innego.
2. Płytki ESP32-S3: przytrzymaj BOOT i naciśnij RESET, żeby wejść w tryb wgrywania, jeśli flasher nie widzi płytki.
3. W aplikacji MeshCore (albo z biblioteki Python) ustaw nazwę węzła i **preset radiowy używany w lokalnej sieci**. Społeczności w UE używają podpasma 869,4–869,65 MHz, np. 869,525 MHz albo presetu „EU/UK narrow" 869,618 MHz, 62,5 kHz, SF8. Wszystkie węzły jednej sieci muszą mieć te same parametry, więc najpierw zapytaj lokalną grupę.
4. Ustaw PIN BLE, jeśli używasz Bluetootha. Jeśli wgrywasz też repeater albo room server, zmień domyślne hasło administratora (`password`).

### 2. Sprawdź radio z Boxa

```bash
python3 -m venv ~/mm-gate && . ~/mm-gate/bin/activate
pip install meshcore
python3 - <<'EOF'
import asyncio
from meshcore import MeshCore, EventType
async def main():
    mc = await MeshCore.create_serial("/dev/ttyUSB0", 115200)
    info = await mc.commands.send_device_query()
    print(info.type, info.payload)
    contacts = await mc.commands.get_contacts()
    print(len(contacts.payload), "contacts")
    await mc.disconnect()
asyncio.run(main())
EOF
```

Na płytkach nRF52 port może się nazywać `/dev/ttyACM0`. Agent MishMesh wypisuje port jako radio szeregowe, ale jeszcze go nie używa.

### 3. Uruchom skrypt mostu (partial, ręcznie)

[Poradnik techniczny](gateway-implementation.md) opisuje cały potok i zawiera szkic. Część MeshCore:

- `await mc.start_auto_message_fetching()`, potem subskrypcja `EventType.CONTACT_MSG_RECV` (wiadomości prywatne: `text`, `pubkey_prefix`) i ewentualnie `EventType.CHANNEL_MSG_RECV` dla jednego kanału;
- wysyłanie: `await mc.commands.send_msg(contact, text)`; kontakt pochodzi z `get_contacts()` albo `mc.get_contact_by_key_prefix("a1b2c3")`; na potwierdzenie doręczenia czekaj na `EventType.ACK`;
- MeshCore uczy się kontaktów z **ogłoszeń (adverts)**: bramka powinna wysłać swoje ogłoszenie po starcie, a nowi użytkownicy MeshCore muszą wysłać swoje (albo zostać dodani z klucza), zanim bramka będzie mogła im odpowiedzieć.

### 4. Mapowanie adresów

| MeshCore | MishMesh (propozycja, zob. poradnik techniczny) |
|---|---|
| klucz publiczny Ed25519, 32 bajty (trasy używają prefiksów 1–3 bajtów) | kontakt zewnętrzny `mc:` + 12 pierwszych znaków hex klucza, osiągany przez nazwaną bramkę; pełny klucz przechowuje bramka |
| nazwa z ogłoszenia (do 32 bajtów, podpisana, nieunikalna) | tylko etykieta |
| tekst zaczynający się od `@alice.9yka` | nazwa odbiorcy w MishMesh |

### 5. Bluetooth czy USB

Model trzonu przewiduje oba warianty: scenariusz S3 (Pi + MeshCore companion przez BLE lub USB) i S4a (telefon z Androidem jako kontroler radia MeshCore). Dla bramki **USB** jest prostsze i bezpieczniejsze: bez parowania, zasilanie z Boxa, bez łącza radiowego między Boxem a płytką. Manifest bloku zajmuje port szeregowy na wyłączność (`serial:auto`) i dzieli pasmo 868 MHz z innymi blokami (`band:868`, `max_duty_cycle: 0.1`).

### 6. Prawo i dobre praktyki

Tak samo jak przy [moście do Meshtastic](meshtastic-bridge.md#6-prawo-i-dobre-praktyki-polska-ue): podpasmo SRD 868 MHz zwolnione z pozwolenia, 500 mW e.r.p., cykl pracy 10%, sprzęt z oznaczeniem CE, bez znaku wywoławczego. Bramka nigdy nie powinna przekazywać ruchliwej grupy MishMesh na kanał LoRa.

## Źródła

- [MeshCore](https://github.com/meshcore-dev/MeshCore) (`src/helpers/BaseChatMesh.h`, `src/MeshCore.h`: `MAX_TEXT_LEN`, `MAX_PACKET_PAYLOAD 184`), [protokół companion](https://docs.meshcore.io/companion_protocol/)
- [meshcore_py](https://github.com/meshcore-dev/meshcore_py) (`create_serial`, `create_ble`, `send_msg`, zdarzenia)
- Seeed: [Get started with ESP32 MeshCore](https://wiki.seeedstudio.com/get_started_with_esp32s3_meshcore/)
- Presety radiowe: [wiki EastMesh](https://wiki.eastmesh.au/meshcore/radio-layer/), [wiki K-Space](https://wiki.k-space.ee/projects/radio/MeshCore)
- Mosty Meshtastic ↔ MeshCore innych autorów (nietestowane przez projekt): [MTMC Bridge](https://sourceforge.net/projects/mtmc-bridge/), [MESH-API](https://github.com/mr-tbot/mesh-api) (obsługa MeshCore oznaczona jako beta)
