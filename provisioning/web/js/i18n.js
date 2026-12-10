// SPDX-License-Identifier: GPL-3.0-or-later
export const STRINGS = {
  en: {
    title: 'Flasher',
    lead: 'Prepare a MishMesh Box (Raspberry Pi) for your router, or flash a LoRa board, straight from this page. Your router password stays in your browser.',
    tab_box: 'MishMesh Box (Raspberry Pi)', tab_lora: 'LoRa and radio boards', tab_help: 'Help',
    step1: '1. Image and setup mode', image: 'Image', mode: 'How will the Box get its settings?',
    mode_router: 'Now: I enter my router login here (simplest)',
    mode_lan: 'Later: on a page in my home network (mm-setup.local)',
    mode_zerotier: 'Later: remotely over ZeroTier (needs internet)',
    step2: '2. Your router', router_hint: 'The login you use for the router admin page. After setup the Box changes this password to a random one and keeps it encrypted on the Box.',
    router_ip: 'Router address', router_user: 'User', router_password: 'Password',
    more: 'More options', gateway_mac: 'Router MAC from the label (binds the image to this router)', keep_password: 'Do not change the router password',
    zt_legend: 'Remote management', zt_network: 'ZeroTier network ID',
    zt_warn: 'Whoever controls this ZeroTier network can reach the Box. Use only a network you trust.',
    step3: '3. The Box', node_name: 'Box name (optional)', country: 'Country (WiFi rules)', valid: 'Settings valid for',
    panel_password: 'Password for the Box setup page (10+ characters)',
    act_build: 'Download my image', act_bootfs: 'Write settings to a flashed SD card', act_json: 'Download settings file', act_link: 'Create a 1-hour link',
    privacy: 'Nothing you type is sent to our server. "Create a link" uploads only an encrypted copy; the key stays in the link itself.',
    lora_intro: 'Connect the board with a USB data cable. ESP32 boards: Chrome, Edge or Opera on a computer (Web Serial). UF2 boards (RP2040, nRF52840): double-press reset first so a USB drive appears.',
    fw_pick: 'Firmware', fw_custom: 'My own file', fw_file: 'Firmware file (.bin or .uf2)', fw_addr: 'Flash address (ESP32 .bin)', fw_erase: 'Erase the whole flash first', fw_go: 'Flash',
    footer: 'MishMesh Network · GPL-3.0-or-later',
    building: 'Building your image', saved: 'Saved', done_build: 'Done. Flash this file with Raspberry Pi Imager ("Use custom") or balenaEtcher, put the card in the Box, connect the Box to the router with a cable and power it on.',
    done_bootfs: 'Settings written to the card. Eject it safely and put it in the Box.',
    done_json: 'Copy this file to the card\'s boot drive as mm/provision.json.',
    done_link: 'Link valid until {t}. It works once. Anyone with the link can read your router login, so send it only over a private channel.',
    drop_ready: 'Settings from a link loaded. Choose how to save them below.',
    no_images: 'No images published yet. You can still download the settings file and copy it onto a generic image.',
    err: 'Error', err_router_ip: 'Enter a valid IPv4 router address.', err_router_credentials: 'Enter the router user or password.',
    err_gateway_mac: 'MAC address format: AA:BB:CC:DD:EE:FF.', err_country: 'Two-letter country code, e.g. PL.',
    err_zerotier_network: 'ZeroTier network ID is 16 hex characters.', err_panel_password: 'Setup page password: at least 10 characters.',
    err_node_name: 'Box name: letters, digits and dashes only.', err_not_bootfs: 'That is not the boot drive of a Raspberry Pi card (no config.txt).',
    err_drop_gone: 'This link was already used or has expired.', err_drop_key: 'This link is damaged (wrong key).',
    err_part_sha256: 'Download damaged (checksum mismatch). Try again.', err_unsupported: 'Your browser cannot do this. Use Chrome, Edge or Opera on a computer.',
    err_not_uf2: 'That file is not a UF2 file.', err_not_uf2_drive: 'That drive is not a board in UF2 bootloader mode (no INFO_UF2.TXT).',
    help: `<h3>Which way should I choose?</h3>
<table><tr><th>You have</th><th>Do this</th></tr>
<tr><td>Raspberry Pi + any router</td><td>Tab "MishMesh Box", mode "Now", "Download my image", flash with Raspberry Pi Imager.</td></tr>
<tr><td>Already flashed generic MishMesh image</td><td>"Write settings to a flashed SD card" (Chrome/Edge) or "Download settings file" and copy it to <code>mm/provision.json</code> on the boot drive.</td></tr>
<tr><td>No router login at hand</td><td>Mode "Later: on a page in my home network". Then open <code>http://mm-setup.local</code> from a computer in the same network.</td></tr>
<tr><td>Helping someone far away</td><td>Mode "Later: remotely over ZeroTier", or create a 1-hour link and send it privately.</td></tr>
<tr><td>LoRa board (Heltec, T-Beam, RAK)</td><td>Tab "LoRa and radio boards".</td></tr></table>
<h3>What a browser cannot do</h3>
<p>Browsers cannot write SD cards or a Raspberry Pi's eMMC directly, and cannot flash router firmware. For SD cards use Raspberry Pi Imager or balenaEtcher with the file from this page.</p>
<h3>Browsers</h3><p>Image download works in every modern browser. Writing to a card, Web Serial and UF2 copy need Chrome, Edge or Opera on a computer. Firefox and Safari do not support Web Serial or WebUSB.</p>`,
  },
  pl: {
    title: 'Flasher',
    lead: 'Przygotuj MishMesh Box (Raspberry Pi) dla swojego routera albo wgraj firmware na płytkę LoRa, prosto z tej strony. Hasło do routera zostaje w Twojej przeglądarce.',
    tab_box: 'MishMesh Box (Raspberry Pi)', tab_lora: 'Płytki LoRa i radiowe', tab_help: 'Pomoc',
    step1: '1. Obraz i sposób konfiguracji', image: 'Obraz', mode: 'Skąd Box weźmie ustawienia?',
    mode_router: 'Teraz: wpisuję tu login do routera (najprościej)',
    mode_lan: 'Później: na stronie w mojej sieci domowej (mm-setup.local)',
    mode_zerotier: 'Później: zdalnie przez ZeroTier (wymaga internetu)',
    step2: '2. Twój router', router_hint: 'Login, którym logujesz się do panelu routera. Po konfiguracji Box zmieni to hasło na losowe i przechowa je zaszyfrowane.',
    router_ip: 'Adres routera', router_user: 'Użytkownik', router_password: 'Hasło',
    more: 'Więcej opcji', gateway_mac: 'MAC routera z naklejki (przypisuje obraz do tego routera)', keep_password: 'Nie zmieniaj hasła routera',
    zt_legend: 'Zarządzanie zdalne', zt_network: 'ID sieci ZeroTier',
    zt_warn: 'Kto kontroluje tę sieć ZeroTier, ten ma dostęp do Boxa. Używaj tylko zaufanej sieci.',
    step3: '3. Box', node_name: 'Nazwa Boxa (opcjonalnie)', country: 'Kraj (przepisy WiFi)', valid: 'Ustawienia ważne przez',
    panel_password: 'Hasło do strony konfiguracji Boxa (min. 10 znaków)',
    act_build: 'Pobierz mój obraz', act_bootfs: 'Zapisz ustawienia na wgraną kartę SD', act_json: 'Pobierz plik ustawień', act_link: 'Utwórz link na 1 godzinę',
    privacy: 'Nic, co wpiszesz, nie trafia na nasz serwer. „Utwórz link” wysyła tylko zaszyfrowaną kopię; klucz jest wyłącznie w samym linku.',
    lora_intro: 'Podłącz płytkę kablem USB do transmisji danych. Płytki ESP32: Chrome, Edge lub Opera na komputerze (Web Serial). Płytki UF2 (RP2040, nRF52840): najpierw dwa razy naciśnij reset, aż pojawi się dysk USB.',
    fw_pick: 'Firmware', fw_custom: 'Mój plik', fw_file: 'Plik firmware (.bin lub .uf2)', fw_addr: 'Adres w pamięci (ESP32 .bin)', fw_erase: 'Najpierw wyczyść całą pamięć', fw_go: 'Wgraj',
    footer: 'MishMesh Network · GPL-3.0-or-later',
    building: 'Buduję Twój obraz', saved: 'Zapisano', done_build: 'Gotowe. Wgraj ten plik programem Raspberry Pi Imager („Use custom”) lub balenaEtcher, włóż kartę do Boxa, połącz Box kablem z routerem i włącz zasilanie.',
    done_bootfs: 'Ustawienia zapisane na karcie. Bezpiecznie ją wysuń i włóż do Boxa.',
    done_json: 'Skopiuj ten plik na dysk rozruchowy karty jako mm/provision.json.',
    done_link: 'Link ważny do {t}. Działa jeden raz. Kto ma link, ten może odczytać login do routera, więc wyślij go tylko prywatnym kanałem.',
    drop_ready: 'Wczytano ustawienia z linku. Wybierz poniżej, jak je zapisać.',
    no_images: 'Nie ma jeszcze opublikowanych obrazów. Możesz pobrać plik ustawień i skopiować go na obraz ogólny.',
    err: 'Błąd', err_router_ip: 'Wpisz poprawny adres IPv4 routera.', err_router_credentials: 'Wpisz użytkownika lub hasło routera.',
    err_gateway_mac: 'Format MAC: AA:BB:CC:DD:EE:FF.', err_country: 'Dwuliterowy kod kraju, np. PL.',
    err_zerotier_network: 'ID sieci ZeroTier ma 16 znaków szesnastkowych.', err_panel_password: 'Hasło strony konfiguracji: co najmniej 10 znaków.',
    err_node_name: 'Nazwa Boxa: tylko litery, cyfry i myślniki.', err_not_bootfs: 'To nie jest dysk rozruchowy karty Raspberry Pi (brak config.txt).',
    err_drop_gone: 'Ten link został już użyty albo wygasł.', err_drop_key: 'Link jest uszkodzony (zły klucz).',
    err_part_sha256: 'Pobieranie uszkodzone (zła suma kontrolna). Spróbuj ponownie.', err_unsupported: 'Twoja przeglądarka tego nie potrafi. Użyj Chrome, Edge lub Opery na komputerze.',
    err_not_uf2: 'To nie jest plik UF2.', err_not_uf2_drive: 'Ten dysk to nie płytka w trybie bootloadera UF2 (brak INFO_UF2.TXT).',
    help: `<h3>Którą drogę wybrać?</h3>
<table><tr><th>Masz</th><th>Zrób tak</th></tr>
<tr><td>Raspberry Pi + dowolny router</td><td>Zakładka „MishMesh Box”, tryb „Teraz”, „Pobierz mój obraz”, wgraj programem Raspberry Pi Imager.</td></tr>
<tr><td>Wgrany już obraz ogólny MishMesh</td><td>„Zapisz ustawienia na wgraną kartę SD” (Chrome/Edge) albo „Pobierz plik ustawień” i skopiuj go jako <code>mm/provision.json</code> na dysk rozruchowy.</td></tr>
<tr><td>Nie mam pod ręką loginu do routera</td><td>Tryb „Później: na stronie w mojej sieci domowej”. Potem otwórz <code>http://mm-setup.local</code> z komputera w tej samej sieci.</td></tr>
<tr><td>Pomagam komuś na odległość</td><td>Tryb „Później: zdalnie przez ZeroTier” albo utwórz link na 1 godzinę i wyślij go prywatnie.</td></tr>
<tr><td>Płytka LoRa (Heltec, T-Beam, RAK)</td><td>Zakładka „Płytki LoRa i radiowe”.</td></tr></table>
<h3>Czego przeglądarka nie potrafi</h3>
<p>Przeglądarka nie zapisze bezpośrednio karty SD ani pamięci eMMC Raspberry Pi i nie wgra firmware do routera. Kartę SD zapisz programem Raspberry Pi Imager lub balenaEtcher z plikiem z tej strony.</p>
<h3>Przeglądarki</h3><p>Pobieranie obrazu działa w każdej nowoczesnej przeglądarce. Zapis na kartę, Web Serial i kopiowanie UF2 wymagają Chrome, Edge lub Opery na komputerze. Firefox i Safari nie obsługują Web Serial ani WebUSB.</p>`,
  },
};
