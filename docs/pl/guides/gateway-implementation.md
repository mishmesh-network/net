# Budowa bramki wiadomości (technicznie)

*Polski · [English](../../guides/gateway-implementation.md) · część [Mostów](bridges.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Projekt **planowanych** bloków bramek `meshtastic`, `meshcore-companion` i `sms`, grudzień 2026. Nic z tej strony nie jest jeszcze zaimplementowane w [mishmesh-network/net](https://github.com/mishmesh-network/net) poza: możliwościami `lora`, `serial-radio` i `cellular` oraz funkcją `gateway` w modelu agenta, wykrywaniem radiów szeregowych w `agent/internal/caps` i manifestem bloku `meshcore-companion`. Formy adresów i koperta wiadomości poniżej to **propozycje** do dyskusji, nie zamrożona specyfikacja. Szkice kodu używają publicznych API bibliotek źródłowych i nie były uruchamiane przez projekt.

## 1. Gdzie działa bramka

W [modelu trzonu](../../architecture/core-model.md) bramka to **blok** rodzaju `gateway` działający na Boxie; Box ma wtedy funkcję **gateway** i nazywa się **Gate**. Blok:

- wymaga możliwości (`lora` dla radia LoRa na USB, `cellular` dla modemu; telefon z Androidem przez HTTP potrzebuje tylko sieci wyspy);
- zajmuje zasoby przez arbitra agenta: port szeregowy **na wyłączność** (`serial:auto`), pasmo 868 MHz **wspólnie** z innymi blokami LoRa (`band:868`, `max_duty_cycle: 0.1`);
- deklaruje łącze warstwy wiadomości z MTU (184 bajty dla MeshCore w istniejącym manifeście);
- działa jako osobny proces (`run.exec`), więc awaria jednego adaptera nie zatrzymuje Boxa.

Proponowane manifesty, do dodania obok [`spec/blocks/meshcore-companion.json`](https://github.com/mishmesh-network/net/blob/main/spec/blocks/meshcore-companion.json), gdy powstanie kod:

| Blok | requires | claims | MTU łącza | exec |
|---|---|---|---|---|
| `meshtastic` | `lora` (USB) albo nic (TCP 4403) | `serial:auto` na wyłączność, `band:868` wspólnie | 200 (tekst) | `mm-block-meshtastic` |
| `meshcore-companion` | `lora` | `serial:auto` na wyłączność, `band:868` wspólnie | 184 (istniejący manifest; tekst 160) | `mm-block-meshcore` |
| `sms` | `cellular` albo nic dla telefonu z Androidem przez HTTP | `modem:auto` na wyłączność | 160 GSM-7 / 70 UCS-2 na część | `mm-block-sms` |

## 2. Potok

```text
adapter-in ─► normalizacja ─► zasady ─► kolejka (trwała) ─► trasowanie ─► adapter-out ─► potwierdzenie
   ▲                                                                                        │
   └──────────────────────────── status doręczenia wraca do nadawcy ◄──────────────────────┘
```

| Etap | Co robi |
|---|---|
| adapter-in | Mówi protokołem natywnym (API Meshtastic, protokół companion MeshCore, ModemManager albo HTTP). Odbiera **wiadomości prywatne do bramki** i najwyżej jeden skonfigurowany kanał. |
| normalizacja | Buduje kopertę (niżej), zamienia tekst na UTF-8 NFC, usuwa znaki sterujące. |
| zasady | Listy dozwolonych, zgoda (opt-in), limity, limit rozmiaru, kontrola pętli, ostrzeżenie, że szyfrowanie end-to-end tu się kończy. |
| kolejka | SQLite (albo pliki) na Boxie, żeby wiadomości przetrwały restart i czekały, gdy łącze LoRa jest zajęte albo telefon wyłączony. |
| trasowanie | Odczytuje cel: prefiks `@nazwa` z sieci zewnętrznych, adres kontaktu zewnętrznego z MishMesh. |
| adapter-out | Dzieli lub skraca, wysyła, czeka na potwierdzenie, ponawia z rosnącą przerwą (np. 30 s, 2 min, 10 min, rezygnacja po 24 h). |

### Koperta wiadomości (propozycja)

```json
{
  "id": "01JF8Z6M2K7Q9W3X5Y1T4R8V0N",
  "from": "mm:alice.9yka",
  "to": "mt:!a1b2c3d4",
  "via": "gate:wro-1.9yka",
  "text": "do zobaczenia o 18",
  "created": "2026-12-13T10:15:00Z",
  "ttl_s": 86400,
  "hops": ["mm", "gate:wro-1.9yka"],
  "origin_net": "mm"
}
```

- `id` to ULID nadawany w pierwszej bramce; kolejka odrzuca duplikaty po `id` oraz po skrócie (`from`, `to`, `text`, minuta) dla sieci, które nie przenoszą identyfikatorów.
- `hops` zapobiega pętlom: bramka nigdy nie odsyła wiadomości do sieci, która już jest na liście, i nigdy nie przekazuje wiadomości, którą sama wysłała (ignoruje też pakiety z własnego numeru węzła lub klucza).

## 3. Adresy i tożsamość

Każda sieć zewnętrzna zachowuje własne identyfikatory; bramka je mapuje (zob. [władza i nazwy](../../architecture/authority-and-naming.md)). Proponowane formy kontaktów zewnętrznych po stronie MishMesh:

| Sieć | Identyfikator natywny | Proponowana forma w MishMesh | Zaufanie |
|---|---|---|---|
| Meshtastic | numer węzła `!a1b2c3d4`, klucz Curve25519 (firmware 2.5+) | `mt:!a1b2c3d4` | klucz zapamiętany przy pierwszym kontakcie (TOFU); zmiana klucza = ostrzeżenie |
| MeshCore | klucz publiczny Ed25519 (32 bajty) | `mc:` + 12 znaków hex klucza, pełny klucz w bramce | podpisane ogłoszenia; klucz zapamiętany |
| SMS | numer telefonu E.164 | `sms:+48600100200` | tylko numer; od strony sieci da się go podrobić, więc nie daje żadnych uprawnień |

Użytkownicy sieci zewnętrznych adresują użytkowników MishMesh prefiksem w tekście: `@alice.9yka tekst`. Bramka szuka nazwy w pamięci podręcznej wyspy albo rejestru. Bez prefiksu odpowiedź trafia do ostatniego użytkownika MishMesh, który pisał do tego kontaktu (tabela sesji z wygasaniem, np. 24 h).

Tekst wychodzący zawsze zaczyna się od krótkiej nazwy nadawcy w MishMesh: `alice.9yka: tekst`. Nazwy wyświetlane użytkowników innych sieci są pokazywane jako etykiety w cudzysłowie, nigdy jako tożsamość.

## 4. Limity rozmiaru

| Cel | Limit na wiadomość | Zachowanie bramki (propozycja) |
|---|---|---|
| Meshtastic | ok. 200 bajtów tekstu UTF-8 (ładunek danych 233 bajty) | podział na najwyżej 3 części `(1/3)`, z odstępami ze względu na czas nadawania |
| MeshCore | 160 bajtów (`MAX_TEXT_LEN`) | tak samo |
| SMS | 160 znaków GSM-7 albo 70 UCS-2; 153/67 na część przy łączeniu | opcjonalna zamiana polskich liter na łacińskie; najwyżej 3 części |
| MishMesh | duży | bez zmian; oznaczenie `[ucięte]`, jeśli druga strona ucięła |

Dla LoRa licz **bajty**, nie znaki: polska litera to 2 bajty, emoji 4.

## 5. Czas nadawania i kolejki

- UE 869,4–869,65 MHz: cykl pracy 10% na urządzenie. Pakiet Meshtastic lub MeshCore w trybie dalekiego zasięgu może trwać ponad sekundę, więc bramka wyśle najwyżej kilkadziesiąt pakietów na minutę, a cała lokalna sieć dzieli kanał.
- Blok trzyma „wiadro żetonów" na łącze (np. 6 pakietów na minutę, seria 3) poniżej `max_duty_cycle` z manifestu.
- Najpierw wiadomości prywatne, potem ruch kanałowy; wiadomości starsze niż `ttl_s` są odrzucane.
- Nigdy nie kopiuj grupy MishMesh ani kanału publicznego do LoRa. Most kanału wymaga zgody obu stron.

## 6. Bezpieczeństwo i prywatność

- **End-to-end kończy się w bramce.** Klient MishMesh musi pokazać, przez którą bramkę idzie kontakt zewnętrzny i że bramka czyta tekst. Domyślnie użytkownik wybiera bramkę; wyspa może ją zaproponować.
- Ponowne szyfrowanie: wiadomości prywatne Meshtastic używają PKI (2.5+); wiadomości prywatne MeshCore są szyfrowane między kluczami; SMS to otwarty tekst.
- Radio bramki jest węzłem w obcej sieci: ustaw klucze administratora (Meshtastic `admin_key`), zmień domyślne hasła administratora MeshCore na repeaterach i room serverach, ustaw PIN BLE albo używaj USB.
- Każdy blok działa jako osobny użytkownik systemu, z dostępem tylko do swojego urządzenia (grupa `dialout` albo reguła udev dla jednego portu).
- Ochrona przed nadużyciami: limity na nadawcę i odbiorcę, zgoda SMS i `STOP`, lista blokad, limity rozmiaru.
- Logi: tylko liczniki i błędy; treść wiadomości jest w kolejce do doręczenia, potem usuwana. Opublikuj zasady bramki.

## 7. Prototyp na Boxie krok po kroku (partial)

1. Box: Raspberry Pi (dowolny model obsługiwany przez MM OS) albo dowolny komputer z Debianem/Ubuntu; Python 3.11+.
2. Radia: wgraj na jedną płytkę Meshtastic, na drugą MeshCore companion (USB) ([most do Meshtastic](meshtastic-bridge.md), [most do MeshCore](meshcore-bridge.md)); opcjonalnie modem SMS albo telefon z Androidem ([most SMS](sms-bridge.md)).
3. Stałe nazwy urządzeń przez udev, żeby porty nie zamieniały się po restarcie:

    ```text
    # /etc/udev/rules.d/90-mm-gate.rules (numery seryjne: udevadm info -a /dev/ttyACM0)
    SUBSYSTEM=="tty", ATTRS{serial}=="<meshtastic-serial>", SYMLINK+="mm-meshtastic"
    SUBSYSTEM=="tty", ATTRS{serial}=="<meshcore-serial>",   SYMLINK+="mm-meshcore"
    ```

4. Środowisko wirtualne: `python3 -m venv /opt/mm-gate && /opt/mm-gate/bin/pip install meshtastic meshcore`.
5. Szkic dwóch adapterów radiowych (wiadomości prywatne Meshtastic ↔ MeshCore, bez trasowania `@nazwa`):

    ```python
    # Szkic nieprzetestowany. Biblioteka Meshtastic wywołuje callback z własnego wątku;
    # biblioteka MeshCore działa na asyncio. Łączy je kolejka.
    import asyncio, meshtastic.serial_interface
    from pubsub import pub
    from meshcore import MeshCore, EventType

    q_to_mc, q_to_mt = asyncio.Queue(), asyncio.Queue()

    async def main():
        loop = asyncio.get_running_loop()
        mt = meshtastic.serial_interface.SerialInterface("/dev/mm-meshtastic")
        my_mt = mt.getMyNodeInfo()["user"]["id"]

        def on_mt_text(packet, interface):
            if packet.get("toId") != my_mt:        # direct messages to the Gate only
                return
            msg = (packet["fromId"], packet["decoded"]["text"])
            loop.call_soon_threadsafe(q_to_mc.put_nowait, msg)
        pub.subscribe(on_mt_text, "meshtastic.receive.text")

        mc = await MeshCore.create_serial("/dev/mm-meshcore", 115200)
        await mc.start_auto_message_fetching()
        async def on_mc_dm(event):
            await q_to_mt.put((event.payload["pubkey_prefix"], event.payload["text"]))
        mc.subscribe(EventType.CONTACT_MSG_RECV, on_mc_dm)

        async def pump_to_mc():
            while True:
                src, text = await q_to_mc.get()
                target = mc.get_contact_by_key_prefix(ROUTES_MT_TO_MC[src])  # your mapping table
                if target:
                    await mc.commands.send_msg(target, f"{src}: {text}"[:160])
                await asyncio.sleep(10)            # crude airtime spacing
        async def pump_to_mt():
            while True:
                src, text = await q_to_mt.get()
                mt.sendText(f"mc:{src}: {text}"[:200], destinationId=ROUTES_MC_TO_MT[src], wantAck=True)
                await asyncio.sleep(10)
        await asyncio.gather(pump_to_mc(), pump_to_mt())

    ROUTES_MT_TO_MC, ROUTES_MC_TO_MT = {}, {}      # filled from config in a real Gate
    asyncio.run(main())
    ```

    Cięcie do 160/200 znaków to tylko zaślepka: prawdziwy blok tnie po **bajtach** i dzieli jak w §4.

6. Uruchom jako usługę systemd pod osobnym użytkownikiem, z `Restart=on-failure`.
7. Testuj na biurku z małą mocą i założonymi antenami; potem z jednym odległym węzłem; potem wpisz wynik na [Testy w terenie](https://github.com/mishmesh-network/net/wiki/PL-Testy-w-terenie).
8. Zanim kod trafi do repozytorium: obowiązują [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md) i [LICENSING.md](https://github.com/mishmesh-network/net/blob/main/LICENSING.md) (istniejący manifest bloku deklaruje GPL-3.0-or-later; biblioteka Python `meshtastic` jest na GPL-3.0, `meshcore` na MIT). Most do Reticulum/LXMF ma dodatkowe zasady: kod pisany przez ludzi, tylko publiczne interfejsy, etykieta `area: rns`.

## 8. Lista kontrolna prawna

| Temat | Meshtastic / MeshCore | SMS |
|---|---|---|
| Widmo | SRD zwolnione z pozwolenia 869,4–869,65 MHz, 500 mW e.r.p., cykl 10% (PL: Dz.U. 2022 poz. 567 ze zmianą z 2023; nowe rozporządzenie w projekcie w 2026) | sieć operatora, po twojej stronie brak kwestii widma |
| Sprzęt | radio z CE, moc w granicach dla zysku anteny | modem albo telefon z CE |
| Tożsamość | niewymagana | SIM zarejestrowana na opiekuna bramki |
| Treść | szyfrowanie dozwolone | operatorzy filtrują smishing i podszywanie (Dz.U. 2023 poz. 1703); bez linków, bez masówek |
| Umowa | brak | regulamin operatora może ograniczać użycie jako bramki; przeczytaj go |
| Ochrona danych | kolejka i logi minimalne | numery telefonów to dane osobowe (RODO) |

Krótkofalarstwo to co innego (znak wywoławczy, bez szyfrowania, nadają tylko licencjonowani): zob. [most DMR](dmr-bridge.md).

## Bramki do innych sieci

Ten sam potok pasuje do każdej sieci. MishMesh przyjmuje bloki bramek dla każdego protokołu, który jest open source i wciąż rozwijany (zasada i kandydaci: [otwarte projekty mesh i LoRa](../research/open-mesh-projects.md)). Nowy blok potrzebuje tylko manifestu w `spec/blocks/`, własnego programu (`run.exec`, dowolny język) i wpisu w [tabeli bramek](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md); agent i trzon się nie zmieniają. W dokumentacji bloku napisz, co przenosi, jaki ma limit rozmiaru i gdzie kończy się szyfrowanie end-to-end.
