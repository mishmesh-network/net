# Mosty

Jak użytkownik MishMesh może wymieniać wiadomości z osobami w **Meshtastic**, **MeshCore** i przez zwykłe **SMS-y**, na najtańszym sprzęcie.

- **Jedna bramka, wiele sieci:** Box (Raspberry Pi albo dowolny komputer z Linuksem) z blokiem bramki dla każdej sieci. Może też przekazywać wiadomości między Meshtastic a MeshCore, które w eterze się nie rozumieją.
- **Najtańszy sprzęt:** płytka ESP32 + SX1262 LoRa (zestaw Seeed XIAO ESP32S3 + Wio-SX1262 od ok. 10,50 GBP, Heltec V3/V4 ok. 20–25 EUR) dla Meshtastic albo MeshCore; dowolny nieużywany telefon z Androidem i kartą SIM albo modem SIMCom A7670E dla SMS.
- **Limity:** Meshtastic ok. 200 bajtów, MeshCore 160 bajtów, SMS 160 znaków albo 70 z polskimi literami. UE 869,4–869,65 MHz: 500 mW e.r.p., 10% czasu nadawania.
- **Prywatność:** szyfrowanie end-to-end MishMesh kończy się w bramce. SMS zawsze przechodzi przez operatora i nigdy nie jest prywatny.
- **Status:** radia, aplikacje i biblioteki działają dziś; skrypt mostu na Boxie to ręczne stanowisko testowe; bloki bramek MishMesh są planowane (istnieje tylko manifest bloku MeshCore).

Poradniki (każdy ma część dla wszystkich i część krok po kroku dla osób technicznych):

- [Mapa mostów](https://docs.mishmesh.network/pl/guides/bridges/)
- [Most do Meshtastic](https://docs.mishmesh.network/pl/guides/meshtastic-bridge/)
- [Most do MeshCore](https://docs.mishmesh.network/pl/guides/meshcore-bridge/)
- [Most SMS](https://docs.mishmesh.network/pl/guides/sms-bridge/)
- [Budowa bramki wiadomości (technicznie)](https://docs.mishmesh.network/pl/guides/gateway-implementation/)

**Otwarci na każdą otwartą sieć:** MishMesh przyjmuje most do każdego protokołu, który jest open source i wciąż rozwijany; bramka to wtyczkowy blok. Kandydaci (Reticulum przez microReticulum/Reticulum-rs, LoRa APRS, MeshCom, LoRaWAN, Bitchat, Briar, Delta Chat, Freifunk i inne), z licencjami i datami ostatnich wydań: [Otwarte projekty mesh i LoRa](https://docs.mishmesh.network/pl/research/open-mesh-projects/).

Krótkofalowcy z licencją: zob. [[Most DMR|PL-Most-DMR]]. Przetestowałeś most? Wpisz wynik w [[Testy w terenie|PL-Testy-w-terenie]].

In English: [[Bridges]].
