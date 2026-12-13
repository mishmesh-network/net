# Most do krótkofalarstwa przez DMR

*Polski · [English](../../guides/dmr-bridge.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Notatka badawcza i projekt, grudzień 2026. Oznaczenia: **today** = działa już teraz na istniejących narzędziach innych projektów, poza kodem MishMesh; **partial** = możliwe z ręcznymi krokami, nieprzetestowane przez projekt od początku do końca; **planned** = zaprojektowane, niezaimplementowane w [mishmesh-network/net](https://github.com/mishmesh-network/net). Projekt nie testował jeszcze niczego z tej strony w eterze. Część prawna to podsumowanie inżynierskie, nie porada prawna.

**Pytanie.** Czy użytkownik MishMesh może wysłać wiadomość tekstową do krótkofalowca o konkretnym znaku (np. `SP6ABC`), który ma radio DMR, na przykład Baofeng DM-32UV?

**Krótka odpowiedź.** Technicznie tak, i to bez żadnego radia w bramce: BrandMeister zamienia wiadomości APRS na SMS DMR. Prawnie wiadomość może nadać tylko **licencjonowany** operator, pod **własnym znakiem**, **otwartym tekstem**. Bramka, przez którą nielicencjonowani użytkownicy MishMesh piszą do sieci amatorskiej, jest niedozwolona. Most przydaje się więc krótkofalowcom korzystającym z MishMesh, a w kierunku odwrotnym (krótkofalarstwo → MishMesh) wszystkim.

## 1. Jak wiadomość może przejść

| Ścieżka | Łańcuch | Nadajnik w bramce | Status |
|---|---|---|---|
| **A. APRS-IS → BrandMeister → SMS DMR** | użytkownik MM → Gate → APRS-IS (zweryfikowany login znaku nadawcy) → most APRS BrandMeistra → SMS DMR na przemienniku lub hotspocie BM odbiorcy | brak | partial (ręcznie) |
| **B. SMSC BrandMeistra** | nadawca w DMR wysyła prywatny SMS `SP6ABC tekst` na ID usługi 262995; wiadomość czeka i jest doręczana, gdy odbiorca pojawi się w BM | brak, ale nadawca musi być w DMR | today, tylko po stronie DMR |
| **C. Własny nadajnik DMR (hotspot)** | Gate → własny serwer DMR (HBlink3/HBNet data gateway) → hotspot MMDVM → SMS DMR prosto na DMR ID odbiorcy, bez BrandMeistra | tak (stacja licencjonowana) | partial (oprogramowanie WIP) |
| **D. Analogowy APRS na 2 m** | Gate → modem programowy Direwolf → dowolne radio FM przez interfejs audio → 144,800 MHz → radio APRS odbiorcy lub iGate | tak (stacja licencjonowana) | partial (ręcznie) |
| **E. LoRa-APRS** | Gate → iGate LoRa-APRS (433,775 MHz) → tracker LoRa-APRS odbiorcy | tak (stacja licencjonowana) | partial (ręcznie) |

Najpraktyczniejsza jest ścieżka A: odbiorca zostaje przy swoim zwykłym DMR, bramce wystarczy internet.

### Ścieżka A szczegółowo

1. **Odbiorca** (krótkofalowiec): ma DMR ID (radioid.net), konto w BrandMeister, a w SelfCare ustawia **Brand** na `Motorola` i **znak APRS** (np. `SP6ABC-7`). W radiu format SMS zgodny z Motorolą (DM-32UV: Digital → SMS Format `M-SMS`). Przemiennik lub hotspot musi przepuszczać dane; nie każdy przemiennik BM to robi.
2. **Nadawca**: licencjonowany krótkofalowiec z tożsamością MishMesh powiązaną ze znakiem (zob. §4).
3. **Gate**: loguje się do APRS-IS znakiem i kodem passcode nadawcy i wysyła jedną wiadomość APRS:

    ```text
    SP6XYZ>APRS,TCPIP*::SP6ABC-7 :Czesc z MishMesh{01
    ```

    Pole adresata ma dokładnie 9 znaków (dopełnione spacjami), tekst do 67 znaków, `{01` to numer wiadomości do potwierdzenia.
4. **BrandMeister** rozpoznaje wiadomość do znaku APRS jednego ze swoich użytkowników i doręcza ją jako SMS DMR na ostatni przemiennik lub hotspot, na którym ten użytkownik był słyszany.
5. **Odpowiedź**: odbiorca wysyła prywatny SMS na ID bramki APRS swojego serwera BM (pierwsze trzy cyfry mastera + `999`, np. `262999` w Niemczech; dla Polski według tego wzoru `260999`, **niepotwierdzone**) z treścią `SP6XYZ-10 tekst odpowiedzi` (znak wielkimi literami). Gate odbiera ją z APRS-IS jako wiadomość do `SP6XYZ-10` i przekazuje użytkownikowi MishMesh.

Ograniczenia: tekst APRS do 67 znaków; niektóre radia DMR pokazują tylko ok. 127 znaków; doręczenie nie jest gwarantowane, a potwierdzenia zależą od radia. Polskie znaki diakrytyczne lepiej pomijać.

## 2. Co DM-32UV potrafi, a czego nie

Egzemplarz Darka: wersja ROW (żłobkowane SK1/SK2), fabryczny firmware `DM32.NRF.01.049`.

| Funkcja | Fabryczny 049 | Źródło |
|---|---|---|
| Wysyłanie i odbiór SMS DMR | tak (format `M-SMS` zgodny z Motorolą) | blog Baofeng, cz. 7 |
| GPS + pozycja przez DMR („cyfrowy APRS” BM) | tak, wbudowany GPS; pozycja prywatnym wywołaniem na ID APRS BM | blog Baofeng, cz. 7 |
| Analogowy APRS AFSK (144,800) | **nie**, ani nadawanie, ani dekodowanie | blog Baofeng, cz. 7 |
| Port danych do komputera (KISS/TNC, PC data) | **nieudokumentowany**; kabel K1 służy tylko do CPS i wgrywania firmware | własny research 2026-11-27 |
| Bluetooth | brak w znalezionych specyfikacjach | |
| Praca jako modem radiowy hotspota | fabrycznie nie. OpenDMR (va3bpf) podaje tryb hotspota MMDVM; **niezweryfikowane** na DM-32UV | raport projektu 2026-11-27 |

Wniosek: DM-32UV jest dobrym **urządzeniem końcowym** (odbiera SMS), ale nie modemem bramki. Po stronie bramki potrzebna jest płytka hotspota albo radio z prawdziwym interfejsem danych.

## 3. Architektura bramki w MishMesh

```text
użytkownik MishMesh ──(czat/LXMF przez MM)──► Gate (Box)
                                              ├─ tożsamość: klucz MM ↔ znak ↔ DMR ID
                                              ├─ zasady: licencjonowany nadawca? otwarty tekst? limit
                                              ├─ adapter A: klient APRS-IS ─► BrandMeister ─► SMS DMR
                                              ├─ adapter C: HBlink3 data gateway ─► hotspot MMDVM (RF)
                                              └─ log: znak, czas, treść (obowiązek dziennika stacji)
```

- **Element i funkcja**: węzeł **Gate**, funkcja `gateway` ([core model](../../architecture/core-model.md), EN). Ścieżki C i D wymagają zdolności `serial-radio` (płytka MMDVM po USB albo karta dźwiękowa + PTT dla Direwolfa).
- **Blok**: przyszły blok bramki `aprs-dmr` z osobnym włącznikiem, domyślnie wyłączony, konfigurowany znakiem operatora.
- **Adresowanie**: użytkownik MishMesh pisze do `SP6ABC`. Gate zamienia znak na DMR ID (baza radioid.net) i na znak APRS z SSID (pyta użytkownika albo próbuje typowych `-7`/`-9`).
- **Kierunek krótkofalarstwo → MishMesh**: odbierać może każdy w MishMesh; Gate nasłuchuje wiadomości do obsługiwanych przez siebie znaków APRS.
- **Brak szyfrowania na odcinku radiowym**: szyfrowanie end-to-end MishMesh kończy się na Gate; przed wysłaniem użytkownik musi zobaczyć wyraźne ostrzeżenie.

Sprzęt dla ścieżki C: Raspberry Pi Zero 2 W + nakładka MMDVM_HS (UHF), Pi-Star albo WPSD, albo radio z rodziny OpenGD77 w trybie hotspota USB (GD-77, DM-1801, MD-UV380; DM-32UV tylko z niezweryfikowanym firmware). Obsługa danych na własnym serwerze: HBlink3 + data gateway z HBNet (KF7EEL), APRS i SMS oznaczone przez autora jako prace w toku.

## 4. Wymagania prawne (Polska, UE/CEPT)

| Zasada | Źródło | Skutek dla bramki |
|---|---|---|
| Nadawanie w pasmach amatorskich wymaga pozwolenia (w PL kategorii 1 lub 3) i znaku wywoławczego | Prawo komunikacji elektronicznej 2024, art. 143; rozporządzenie Ministra Cyfryzacji z 19 marca 2026 (Dz.U. 2026 poz. 406) | Wysyłać mogą tylko licencjonowani; znak nadawcy musi być w wiadomości |
| Stacja bezobsługowa wymaga pozwolenia kategorii 5, znak z prefiksem `SR`, maks. 15 W powyżej 30 MHz | Dz.U. 2026 poz. 406, § 2 i § 21 | Gate z własnym nadajnikiem (ścieżki C, D, E) pracujący bez obsługi może wymagać pozwolenia kategorii 5; zapytaj UKE. W ścieżce A bramka nie ma nadajnika |
| Służba amatorska służy samokształceniu, łączności wzajemnej i badaniom technicznym, bez celów zarobkowych | Regulamin Radiokomunikacyjny ITU, nr 1.56 | Żadnego płatnego ruchu, reklam ani wiadomości biznesowych |
| Międzynarodowe wiadomości w imieniu osób trzecich tylko w sytuacjach kryzysowych (chyba że administracje się umówią) | RR ITU art. 25.3 | Nielicencjonowani użytkownicy MishMesh nie mogą pisać do sieci amatorskiej |
| Zakaz kodowania w celu ukrycia treści | RR ITU art. 25.2A | Tylko otwarty tekst; bez szyfrowania MishMesh na odcinku radiowym |
| Passcode APRS-IS jest związany ze znakiem; pozwala wprowadzać ruch, który może trafić na RF, tylko licencjonowanym | opis serwerów APRS-IS | Gate używa znaku **nadawcy**, nie jednego wspólnego znaku operatora |

CEPT T/R 61-01 pozwala licencjonowanym gościom pracować w innych krajach CEPT, ale krajowe przepisy o stacjach bezobsługowych i ruchu osób trzecich nadal obowiązują.

## 5. Wykonalność

| Scenariusz | Ocena |
|---|---|
| Licencjonowany użytkownik MM → krótkofalowiec z radiem DMR, przez APRS-IS + BrandMeister | wykonalne już dziś ręcznie; adapter w Gate planowany |
| Krótkofalowiec (DMR/APRS) → dowolny użytkownik MM | wykonalne; użytkownicy MM bez licencji tylko odbierają |
| Nielicencjonowany użytkownik MM → krótkofalowiec przez radio | **niedozwolone** (poza realnym zagrożeniem) |
| DM-32UV jako radio bramki | nie na fabrycznym firmware |
| Kod bramki w tym repozytorium | planned: zdolność `serial-radio` i funkcja `gateway` istnieją w modelu agenta; brak bloku APRS ani DMR ([gateways](https://github.com/mishmesh-network/net/blob/main/services/gateways/README.md)) |

## 6. Wypróbuj ręcznie (dla licencjonowanych)

1. Załóż DMR ID w radioid.net i konto w BrandMeister; w SelfCare ustaw Brand `Motorola` i znak APRS.
2. Zaprogramuj DM-32UV: format SMS `M-SMS`, kanał na przemienniku BM albo na własnym hotspocie, który przepuszcza dane.
3. Wyślij prywatny SMS `ECHO` na 262995 (SMSC BrandMeistra). Jeśli przyjdzie odpowiedź, SMS w Twojej konfiguracji działa.
4. Z klienta APRS z Twoim zweryfikowanym passcode (APRSdroid, YAAC, Xastir) wyślij wiadomość do własnego znaku APRS, np. `SP6ABC-7`. Powinna dotrzeć do radia jako SMS.
5. Zgłoś wynik na stronie wiki [Testy w terenie](https://github.com/mishmesh-network/net/wiki/PL-Testy-w-terenie) albo na Discordzie. Potwierdzone wyniki przeniosą wiersze tej strony z partial na today.

## 7. Alternatywy

- **Analogowy APRS** (ścieżka D): dowolne radio FM na 2 m (Quansheng UV-K5 z alternatywnym firmware, AnyTone D878UV) + Direwolf. Dojrzałe, działa z każdym iGate APRS, wymaga licencji.
- **AnyTone D878UV / D578**: SMS DMR, analogowy APRS i Bluetooth; według autora HBNet SMS działa.
- **LoRa-APRS** (ścieżka E): tanie płytki ESP32 LoRa na 433,775 MHz; pasmo amatorskie, wymaga licencji.
- **Meshtastic / MeshCore** na 868 MHz: bez licencji, dla każdego; docelowa bramka MishMesh dla osób bez licencji (planowana). To nie jest sieć amatorska.

## Źródła

Lista źródeł jest w [wersji angielskiej](../../guides/dmr-bridge.md#sources).
