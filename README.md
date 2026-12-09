# ASCIIAnimal

**Nederlands** · [English](README.en.md)

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal-icoon">

Zorg voor een virtueel huisdier in je terminal, getekend in de stijl van Japanse ASCII-art.
Je bedient het spel met het toetsenbord en kunt het in je eigen tempo spelen.

ASCIIAnimal is een fork van [Termagotchi](https://github.com/ezeoleaf/termagotchi) van
[Eze Olea Figueroa](https://github.com/ezeoleaf), gebaseerd op v0.2.0. De oorspronkelijke geschiedenis,
naamsvermelding en MIT-licentie zijn behouden. Tot en met versie 0.4.3 heette het project TTYmagotchi.

De huidige versie is **0.8.5**.

## Installeren

Download het pakket voor jouw distributie bij de nieuwste
[release](https://github.com/rene-timmermans/ASCIIAnimal/releases/latest). Je pakketbeheerder installeert
alles wat ASCIIAnimal nodig heeft automatisch mee, ook de lettertypen waarin de dieren getekend zijn
(DejaVu Sans Mono, Noto Sans CJK en Noto Color Emoji). Daarna staat ASCIIAnimal in het menu (Spellen),
of start je het in een terminal met `asciianimal`.

De menustarter `asciianimal-launch` opent een eigen terminalvenster. Hij volgt de terminalkeuze van
`xdg-terminal-exec` als dat beschikbaar is, anders de KDE- of GNOME-instelling, de variabele `TERMINAL`
of een beschikbare terminal. Konsole, Kitty, Foot, Alacritty en Xfce Terminal krijgen waar mogelijk
het ASCIIAnimal-icoon of een eigen vensteridentiteit. Andere terminals starten met hun normale icoon.
Met `ASCIIANIMAL_TERMINAL=kitty asciianimal-launch` kun je de keuze expliciet instellen; de waarde is
één programmanaam of volledig pad, zonder extra shellargumenten. Starten via `asciianimal` blijft
het spel in je huidige terminal openen.

Konsole kan onder native Wayland alsnog onder het terminalicoon verschijnen. In KDE kun je dan een
vensterregel maken die zowel Konsole als de venstertitel `ASCIIAnimal` herkent en de desktopbestandsnaam
op `asciianimal` zet. Zo blijft de regel beperkt tot het spel. Een eigen taakbalkicoon hangt af van
ondersteuning door de terminal en de desktop.

Voer het installatiecommando uit in de downloadmap en vervang `<versie>` door het versienummer op het pakket.

| Distributie | Installeren | Verwijderen |
|---|---|---|
| Arch Linux, SteamOS, Manjaro, EndeavourOS | `sudo pacman -U ./asciianimal-<versie>-1-x86_64.pkg.tar.zst` | `sudo pacman -R asciianimal` |
| Debian 13, recente Ubuntu | `sudo apt install ./asciianimal_<versie>-1_amd64.deb` | `sudo apt remove asciianimal` |
| Fedora | `sudo dnf install ./asciianimal-<versie>-1.x86_64.rpm` | `sudo dnf remove asciianimal` |

Had je TTYmagotchi geïnstalleerd? Het pakket van ASCIIAnimal vervangt het vanzelf (pacman vraagt of het oude
pakket weg mag; antwoord met ja), en je huisdier verhuist automatisch mee.

De pakketten zijn voor **x86-64 / amd64** en worden bij iedere release gebouwd, geïnstalleerd en getest.
Gebruik `apt`, `dnf` of `pacman` zoals hierboven: een kale `dpkg -i` installeert de lettertypen niet mee.
Controleer downloads met `sha256sum -c SHA256SUMS`.

**Zonder installatie**, bijvoorbeeld op een Steam Deck, werkt het losse programma uit het archief
`asciianimal-<versie>-linux-amd64.tar.gz`:

```sh
tar xzf asciianimal-<versie>-linux-amd64.tar.gz
install -Dm755 asciianimal-<versie>/bin/asciianimal ~/.local/bin/asciianimal
```

Installeer dan zelf de lettertypen, bijvoorbeeld `sudo pacman -S ttf-dejavu noto-fonts-cjk noto-fonts-emoji`.
Terminals gebruiken ze vanzelf voor tekens die hun eigen lettertype mist.

**Vanuit de broncode** (Go 1.24 of nieuwer): `make build` en daarna `./bin/asciianimal`, of
`go install github.com/rene-timmermans/asciianimal/cmd/asciianimal@latest`.

## Gebruik

Start `asciianimal` in een terminal; `asciianimal --version` toont de versie. Maak het venster groot voor
de gedetailleerde tekeningen; in een klein venster tekent ASCIIAnimal compacte versies.

| Toets | Actie |
|---|---|
| s / Esc / Ctrl+S | Terug naar Status |
| f / Ctrl+F | Voeren |
| p / Ctrl+P | Spelen |
| z / Ctrl+L | Slapen |
| y / Ctrl+Y | Verzorging |
| o / Ctrl+O | Opties: taal en tempo |
| e / Ctrl+E | Gebeurtenissen |
| h / Ctrl+H | Hulp en verzorgingstips |
| r / Ctrl+R | Opnieuw beginnen (met bevestiging) |
| q / Ctrl+C | Afsluiten: pauzeren of verder leven kiezen |

Gebruik de pijltjes om door het menu te gaan en Enter om een optie te kiezen.
Met **h** open je de hulp in het spel.

## Opslaan en afsluiten

Bij het afsluiten kies je of het spel pauzeert of verdergaat terwijl het venster gesloten is.
Bij de volgende start wordt die keuze toegepast.

Je huisdier en instellingen staan versleuteld en met integriteitscontrole in
`~/.config/asciianimal/config.yml`. Handmatig gewijzigde saves worden geweigerd;
het spel begint dan niet stilzwijgend opnieuw. Maak voor herstel altijd een back-up van
**config.yml én .save-key samen**. Verwijder of wijzig de sleutel niet. Versies vóór 0.7 kunnen deze beveiligde save niet lezen.

Een bestaande leesbare save wordt bij de eerste keer opslaan eenmalig overgenomen,
met een kopie in `config.yml.legacy-backup`. Ook een save van TTYmagotchi of het
originele Termagotchi wordt overgenomen; het origineel blijft ongewijzigd.
De beveiliging blokkeert eenvoudig waarden aanpassen in YAML. Iemand die het programma
of de sleutel op zijn eigen computer bewust aanpast, kan een lokaal spel nog omzeilen.

## Taal

ASCIIAnimal is er in het Engels, Nederlands, Frans, Spaans en Duits. Kies een andere taal via **Opties**
(Ctrl+O); de keuze geldt meteen en wordt met je huisdier bewaard.

## Wat er nieuw is

**[0.8.5](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.5)** Kleine aanpassingen aan het spelverloop.

**[0.8.4](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.4)** Een eigen menustarter met terminalkeuze en ondersteuning voor het programma-icoon in de taakbalk.

**[0.8.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.3)** Details van het programma-icoon gecorrigeerd.

**[0.8.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.2)** Nieuw programma-icoon in alle Linux-pakketten.

**[0.8.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.1)** Lager CPU-gebruik door minder vaak het terminalvenster te verversen.

**[0.8.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.0)** Nieuwe sneltoetsen, een kortere hulpbalk en verbeteringen aan het spelverloop. Geïnspireerd op verbeteringen in [Termagotchi](https://github.com/ezeoleaf/termagotchi/pull/9).

**[0.7.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.7.0)** Beveiligde opslag, afscherming van testdiertjes en bij
afsluiten kiezen of je diertje pauzeert of verder leeft.

**[0.6.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.2)** Enkele animatiefouten verholpen.

**[0.6.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.1)** Een tekening bijgewerkt.

**[0.6.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.0)** Vloeiendere animaties.

**[0.5.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.1)** Het juiste versienummer
bij installeren met `go install`.

**[0.5.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.0)** TTYmagotchi heet voortaan
ASCIIAnimal. Het nieuwe pakket vervangt het oude en je huisdier verhuist automatisch mee.

**[0.4.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.3)** Aanpassingen aan het spelverloop en een duidelijker programma-icoon.

**[0.4.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.2)** Het statusscherm en het logboek geven duidelijkere feedback.

**[0.4.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.1)** Het instelbare speltempo en de bijbehorende hulptekst zijn bijgewerkt.

**[0.4.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.0)** Vernieuwde ASCII-tekeningen, vloeiendere animaties en een eigen programma-icoon. De pakketten installeren de benodigde lettertypen mee.

**[0.3.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.3.2)** Eerste uitgave met Linux-pakketten voor Arch, Debian/Ubuntu en Fedora. Het spel is beschikbaar in vijf talen.

## Ontwikkelen

```sh
make build
go test -race ./...
go vet ./...
python3 scripts/smoke_test.py bin/asciianimal
```

GitHub bouwt releases bij een tag `v<versie>`.

## Licentie

ASCIIAnimal is vrije software onder de [MIT-licentie](LICENSE), overgenomen van Termagotchi, inclusief de
oorspronkelijke copyrightvermelding: Copyright (c) 2025 Eze Olea Figueroa. Voor het oorspronkelijke project
kun je terecht in [de upstream-repository](https://github.com/ezeoleaf/termagotchi); de AUR- en
Homebrew-pakketten van Termagotchi installeren dat project, niet deze fork.

## Dankwoord

- **Eze Olea Figueroa** voor [Termagotchi](https://github.com/ezeoleaf/termagotchi): het oorspronkelijke
  spel, de ASCII-art en de MIT-gelicentieerde basis.
- Rene Timmermans voor de richting van deze fork en de uitgebreide verzorging, animaties en spelopzet,
  uitgewerkt met hulp van AI-assistenten.
- [Nederlandse Voornamenbank / Meertens Instituut](https://nvb.meertens.knaw.nl/downloads/Top_eerste_voornamen_NL_2022.zip)
  voor de voornamen van 2022.
- De tekenstijl is geïnspireerd op de Japanse ASCII-art-traditie en de
  [ASCII-art-stickers van noriko](https://store.line.me/stickershop/product/15658844/en); alle tekeningen
  in ASCIIAnimal zijn eigen werk.
- De makers van [tview](https://github.com/rivo/tview), [tcell](https://github.com/gdamore/tcell),
  [uniseg](https://github.com/rivo/uniseg) en [yaml.v3](https://github.com/go-yaml/yaml).
