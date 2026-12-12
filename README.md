# ASCIIAnimal

**Nederlands** · [English](README.en.md)

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal-icoon">

Zorg voor een virtueel huisdier in je terminal, getekend in de stijl van Japanse ASCII-art.
Je speelt met het toetsenbord en ontdekt gaandeweg hoe je dier op je reageert.

## Wat het kan

**Verzorgen en spelen**

- Bekijk in het statusscherm wat je huisdier nodig heeft. Borstelen, wassen, voeren en slapen hebben elk hun eigen ASCII-animatie. In een ruim terminalvenster zie je ook de kleine bewegingen.
- Speel samen een minispel. In het logboek kun je teruglezen wat er met je huisdier is gebeurd.

**Op je eigen tempo**

- Je dier leeft verder als je het spel afsluit. In **Opties** kun je het tempo aanpassen en een pauze aanzetten voor de volgende keer dat je afsluit. Zo’n pauze kost één leven. Zodra je verder speelt, staat de optie weer uit.
- Speel in het Nederlands, Engels, Frans, Spaans of Duits. Je taalkeuze en instellingen worden samen met je huisdier bewaard.

**Bediening**

- Blader met de pijltjes en kies met Enter. Met **f** voer je je dier, met **p** ga je spelen en met **h** open je de hulp met verzorgingstips.

<details>
<summary>Alle sneltoetsen</summary>

| Toets | Actie |
|---|---|
| s / Esc / Ctrl+S | Terug naar Status |
| f / Ctrl+F | Voeren |
| p / Ctrl+P | Spelen |
| z / Ctrl+L | Slapen |
| y / Ctrl+Y | Verzorging |
| o / Ctrl+O | Opties voor taal, tempo en pauzeren |
| e / Ctrl+E | Gebeurtenissen |
| h / Ctrl+H | Hulp en verzorgingstips |
| r / Ctrl+R | Opnieuw beginnen (met bevestiging) |
| q / Ctrl+C | Opslaan en afsluiten |

</details>

<details>
<summary>Je huisdier bewaren of overzetten</summary>

Je huisdier en instellingen staan versleuteld en met integriteitscontrole in
`~/.config/asciianimal/config.yml`. Handmatig gewijzigde saves worden geweigerd;
het spel begint dan niet stilzwijgend opnieuw. Maak voor herstel altijd een back-up van
**config.yml én .save-key samen**. Verwijder of wijzig de sleutel niet. Versies vóór 0.7 kunnen deze beveiligde save niet lezen.

Een bestaande leesbare save wordt bij de eerste keer opslaan eenmalig overgenomen,
met een kopie in `config.yml.legacy-backup`. Ook een save van TTYmagotchi of het
originele Termagotchi wordt overgenomen; het origineel blijft ongewijzigd.
De beveiliging blokkeert eenvoudig waarden aanpassen in YAML. Iemand die het programma
of de sleutel op zijn eigen computer bewust aanpast, kan een lokaal spel nog omzeilen.

</details>

## Installeren

Download het pakket voor jouw Linux-distributie bij de [nieuwste release](https://github.com/rene-timmermans/ASCIIAnimal/releases/latest).
De pakketten zijn voor **x86-64 (amd64)**. Je pakketbeheerder installeert ook de lettertypen voor de tekeningen.
Open een terminal in de downloadmap. De bestandsnamen hieronder horen bij versie **0.9.1**.

| Distributie | Installeren | Verwijderen |
|---|---|---|
| Arch Linux, SteamOS, Manjaro, EndeavourOS | `sudo pacman -U ./asciianimal-0.9.1-1-x86_64.pkg.tar.zst` | `sudo pacman -R asciianimal` |
| Debian 13 en Ubuntu (getest op 24.04 LTS) | `sudo apt install ./asciianimal_0.9.1-1_amd64.deb` | `sudo apt remove asciianimal` |
| Fedora | `sudo dnf install ./asciianimal-0.9.1-1.x86_64.rpm` | `sudo dnf remove asciianimal` |

Open **ASCIIAnimal** vanuit het toepassingenmenu onder **Spellen**, of typ `asciianimal` in je terminal.
Had je TTYmagotchi al geïnstalleerd? Het nieuwe pakket vervangt het oude en je huisdier verhuist mee.

<details>
<summary>Los programma gebruiken, bijvoorbeeld op een Steam Deck</summary>

Pak het Linux-archief uit en start het spel vanuit de uitgepakte map.

```sh
tar -xzf asciianimal-0.9.1-linux-amd64.tar.gz
./asciianimal-0.9.1/bin/asciianimal
```

Voor deze versie heb je DejaVu Sans Mono, Noto Sans CJK en Noto Color Emoji nodig. Op Arch installeer je die met
`sudo pacman -S ttf-dejavu noto-fonts-cjk noto-fonts-emoji`. Met
`install -Dm755 asciianimal-0.9.1/bin/asciianimal ~/.local/bin/asciianimal` zet je het programma in je persoonlijke bin-map.

</details>

<details>
<summary>Een terminal kiezen voor de menustarter</summary>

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

</details>

<details>
<summary>Downloads controleren of vanuit de broncode bouwen</summary>

Download `SHA256SUMS` naar dezelfde map als het pakket. Met `sha256sum --ignore-missing -c SHA256SUMS` controleer je de bestanden die je hebt gedownload.

Bouw het spel met Go 1.24 of nieuwer vanuit de projectmap.

```sh
make build
./bin/asciianimal
```

Je kunt het ook installeren met `go install github.com/rene-timmermans/asciianimal/cmd/asciianimal@latest`.
Voor de ontwikkelcontroles gebruik je `go test -race ./...`, `go vet ./...` en `python3 scripts/smoke_test.py bin/asciianimal`.

</details>

## Wat er nieuw is

**[0.9.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.9.1)** Verbeterde spelbediening.

**[0.9.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.9.0)** Pauzeren regel je voortaan in Opties. De gemarkeerde hongertijd volgt de gekozen spelsnelheid.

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

## Licentie

ASCIIAnimal is vrije software onder de [MIT-licentie](LICENSE). Het bouwt voort op versie 0.2.0 van
[Termagotchi](https://github.com/ezeoleaf/termagotchi) van Eze Olea Figueroa. Copyright (c) 2025 Eze Olea Figueroa.

<details>
<summary>Dankwoord</summary>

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

</details>
