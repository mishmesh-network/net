# Most DMR

Czy użytkownik MishMesh może wysłać wiadomość do krótkofalowca o konkretnym znaku (np. `SP6ABC`), który ma radio DMR, na przykład Baofeng DM-32UV?

- **Technicznie tak, bez radia w bramce:** Gate wysyła wiadomość APRS przez APRS-IS, a BrandMeister doręcza ją jako SMS DMR na przemiennik lub hotspot odbiorcy. Warianty z własnym nadajnikiem: hotspot MMDVM + data gateway HBlink3, analogowy APRS z Direwolfem, LoRa-APRS.
- **Prawnie wysyłać mogą tylko licencjonowani operatorzy**, pod własnym znakiem i otwartym tekstem. Użytkownicy MishMesh bez licencji mogą odbierać wiadomości od krótkofalowców, ale nie wysyłać.
- **DM-32UV** (fabryczny firmware 049): SMS DMR i GPS tak, analogowy APRS nie, brak udokumentowanego portu danych. Dobry odbiornik wiadomości, nie modem bramki.
- **Status:** projekt i testy ręczne; w MM OS nie ma jeszcze kodu bramki.

Pełny poradnik (ścieżki, architektura, przepisy w Polsce i UE/CEPT, test ręczny): [Most do krótkofalarstwa przez DMR](https://docs.mishmesh.network/pl/guides/dmr-bridge/).

Testowałeś w eterze? Dopisz wynik w [[Testy w terenie|PL-Testy-w-terenie]].

English: [[DMR Bridge]].
