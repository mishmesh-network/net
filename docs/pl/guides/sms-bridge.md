# Most SMS (GSM)

*Polski · [English](../../guides/sms-bridge.md) · część [Mostów](bridges.md). Wersja angielska jest wiążąca; ta strona jest jej tłumaczeniem.*

!!! note "Status"
    Notatka badawcza i projekt, grudzień 2026. **Today**: wysyłanie i odbieranie SMS z Linuksa (ModemManager, Gammu) albo z telefonu z Androidem (SMS Gateway for Android). **Partial**: skrypt mostu na Boxie, ręcznie, nieprzetestowany przez projekt od początku do końca. **Planned**: blok bramki MishMesh `sms`. Ceny są orientacyjne; uwagi prawne to nie porada prawna.

## Dla wszystkich

**Co to daje.** Prawie każdy telefon na świecie odbiera SMS-y, nawet bez internetu i bez smartfona. Most SMS pozwala użytkownikowi MishMesh dotrzeć do osoby spoza sieci (sąsiada, rodzica ze zwykłym telefonem), a tej osobie odpowiedzieć.

**Uczciwe ograniczenie.** SMS **nie jest** prywatny i **nie jest** wolny od firm: każda wiadomość przechodzi przez operatora, który widzi treść i oba numery, a w Polsce każda karta SIM jest zarejestrowana na osobę. Most SMS to drzwi do ludzi spoza sieci, nie prywatny kanał. Wewnątrz MishMesh wiadomości są szyfrowane end-to-end; na odcinku SMS już nie.

**Jak to wygląda dla użytkownika.**

- Użytkownik MishMesh pisze do kontaktu typu telefon, np. `sms:+48600100200`. Odbiorca dostaje SMS z numeru bramki: `alice.9yka: do zobaczenia o 18 (odpowiedz: @alice.9yka tekst)`.
- Osoba z telefonem odpowiada SMS-em na numer bramki, zaczynając od nazwy w MishMesh: `@alice.9yka OK`. Jeśli po prostu naciśnie „odpowiedz", bramka przekaże odpowiedź ostatniemu użytkownikowi MishMesh, który pisał na ten numer.

**Czego potrzebujesz (od najtańszego).**

| Wariant | Sprzęt | Cena orientacyjna | Uwagi |
|---|---|---|---|
| 1. Telefon jako bramka SMS | dowolny nieużywany telefon z Androidem + SIM, na ładowarce, w tej samej sieci co Box | 0 zł, jeśli masz | aplikacja open source SMS Gateway for Android (Apache-2.0) w trybie **local server** |
| 2. Modem LTE w Boxie | płytka SIMCom A7670E albo nakładka HAT na Raspberry Pi (LTE Cat-1 z powrotem do 2G) | moduł ok. 5,50 USD, HAT ok. 149 zł | zasilacz 2 A na szczyty prądu przy nadawaniu |
| 3. Modem USB | dowolny modem USB obsługiwany przez ModemManager (tryb „stick"/szeregowy, nie „HiLink" z panelem www) | używane są tanie | sprawdź obsługę przed zakupem |
| Niezalecane | SIM800L (tylko 2G) | bardzo tani | sieci 2G są wyłączane; T-Mobile Polska zapowiedział 2G do 31 grudnia 2027 |

Do tego karta SIM z pakietem SMS. Wiele polskich ofert na kartę ma nielimitowane SMS-y krajowe, ale sprawdź regulamin swojej oferty (zob. uwagi prawne).

## Dla osób technicznych: krok po kroku

### Wariant 1: telefon z Androidem jako bramka SMS

1. Zainstaluj **SMS Gateway for Android** (capcom6, Apache-2.0) z oficjalnej strony wydań albo ze sklepu, nadaj uprawnienia SMS, włącz **Local Server** i uruchom go. Aplikacja pokaże lokalny adres IP, port (8080) oraz wygenerowanego użytkownika i hasło.
2. **Nie** włączaj trybu chmury: kieruje wiadomości przez zewnętrzny serwer, co przeczy idei MishMesh.
3. Test z Boxa:

    ```bash
    curl -X POST -u USER:PASS -H "Content-Type: application/json" \
      -d '{"textMessage":{"text":"Test z bramki MishMesh"},"phoneNumbers":["+48600100200"]}' \
      http://IP_TELEFONU:8080/message
    ```

4. SMS przychodzące: zarejestruj webhook dla zdarzenia `sms:received`, wskazujący na program mostu na Boxie (zob. dokumentację webhooków aplikacji; w trybie lokalnym adresy prywatne wymagają HTTPS, zwykłe HTTP tylko dla `127.0.0.1`).
5. Trzymaj telefon w WiFi wyspy (albo na tetheringu USB) i na zasilaniu; wyłącz optymalizację baterii dla aplikacji.

### Wariant 2 lub 3: modem w Boxie

1. Podłącz modem, włóż SIM (PIN wyłączony albo ustawiony w ModemManager) i sprawdź:

    ```bash
    sudo apt install modemmanager
    mmcli -L                                   # lista modemów, np. /Modem/0
    mmcli -m 0                                 # stan, sygnał, operator
    ```

2. Wysyłanie i odczyt SMS:

    ```bash
    mmcli -m 0 --messaging-create-sms="text='Test z bramki MishMesh',number='+48600100200'"
    mmcli -s 0 --send                          # 0 = numer SMS wypisany wyżej
    mmcli -m 0 --messaging-list-sms            # wiadomości przychodzące
    mmcli -s 1                                 # odczyt jednej
    ```

3. Alternatywy: **Gammu** (demon `gammu-smsd` z katalogiem kolejki albo bazą, `gammu-smsd-inject TEXT +48... -text "..."`) albo surowe komendy AT przez port szeregowy (`AT+CMGF=1`, `AT+CMGS="+48..."`, tekst, Ctrl-Z; `AT+CSCS="UCS2"` dla polskich liter). Niektóre modemy wymagają ustawienia numeru centrum SMS (`AT+CSCA`).

### Mapowanie adresów

| SMS | MishMesh (propozycja, zob. poradnik techniczny) |
|---|---|
| numer telefonu w formacie E.164, `+48600100200` | kontakt zewnętrzny `sms:+48600100200` osiągany przez nazwaną bramkę |
| bez nazw, bez kluczy | bramka trzyma małą tabelę: numer telefonu ↔ użytkownicy MishMesh, z którymi rozmawiał |
| tekst zaczynający się od `@alice.9yka` | nazwa odbiorcy w MishMesh |

### Długość i kodowanie

- Jeden SMS: **160** znaków w 7-bitowym alfabecie GSM albo **70** w UCS-2. Jedna polska litera (ą, ć, ę, ł, ń, ó, ś, ź, ż) przełącza całą wiadomość na UCS-2.
- Długie wiadomości dzielone są na części po 153 (GSM) albo 67 (UCS-2) znaków i sklejane przez telefon; każda część jest płatna osobno.
- Zasada bramki (propozycja): nadawca wybiera „z polskimi literami (70 na SMS)" albo „bez ogonków (160 na SMS)", wiadomość z mostu ma najwyżej 3 części.

### Zasady, których bramka musi pilnować

- **Zgoda (opt-in)**: SMS tylko na numery, które najpierw napisały do bramki (np. `START`) albo które użytkownik MishMesh potwierdził. `STOP` blokuje numer.
- **Limity** na użytkownika MishMesh i na numer; żadnych wysyłek masowych; żadnych linków w SMS-ach wychodzących (operatorzy blokują wzorce smishingu).
- **Bez podszywania się**: nadawcą jest zawsze własny numer bramki; nazwa z MishMesh jest w treści.
- **Logi**: numery telefonów to dane osobowe. Przechowuj tylko to, co potrzebne do doręczenia, usuwaj po doręczeniu, opublikuj zasady bramki.

### Uwagi prawne (Polska)

- **Rejestracja SIM**: od ustawy antyterrorystycznej z 2016 r. każda polska karta na kartę jest zarejestrowana na osobę. Numer bramki identyfikuje jej opiekuna.
- **Nadużycia**: ustawa o zwalczaniu nadużyć w komunikacji elektronicznej (Dz.U. 2023 poz. 1703) zobowiązuje operatorów do blokowania smishingu i podszywania się pod numery; bramka przekazująca anonimowe teksty na dowolne numery może zostać zablokowana. Zgoda i limity mają znaczenie.
- **Regulamin operatora**: niektóre regulaminy polskich operatorów zabraniają kierowania przez kartę SIM ruchu z innych sieci bez zgody operatora (np. zapis w regulaminie pakietu SMS w Play). Mała bramka społeczna z opt-in to zwykle użytek osobisty, ale przeczytaj regulamin swojej oferty; usługa firmowa lub masowa wymaga umowy z dostawcą SMS.
- **RODO**: opiekun bramki odpowiada za numery telefonów i treści, które przetwarza.
- Odcinek SMS może być legalnie podsłuchiwany, a operatorzy przechowują metadane; powiedz o tym użytkownikom, zanim coś wyślą.

## Źródła

- [SMS Gateway for Android](https://github.com/capcom6/android-sms-gateway), [local server](https://docs.sms-gate.app/getting-started/local-server/), [webhooki](https://docs.sms-gate.app/features/webhooks/)
- [ModemManager `mmcli`](https://modemmanager.org/docs/modemmanager/), [Gammu SMSD](https://wammu.eu/docs/manual/smsd/)
- SIMCom A7670E: [wiki Waveshare](https://www.waveshare.com/wiki/A7670E_Cat-1/GNSS_HAT), oferta LCSC (grudzień 2026)
- 2G w Polsce: [Spider's Web, maj 2026](https://spidersweb.pl/2026/05/t-mobile-siec-2g-wylaczenie-termin-data.html)
- [Dz.U. 2023 poz. 1703](https://eli.gov.pl/eli/DU/2023/1703/ogl); rejestracja SIM: [PAP](https://www.pap.pl/mediaroom/od-kiedy-karty-sim-nie-mozna-juz-kupic-anonimowo-co-mowia-przepisy)
