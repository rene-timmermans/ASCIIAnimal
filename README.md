# ASCIIAnimal

**Nederlands** · [English](README.en.md)

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal-icoon">

Een geanimeerd virtueel huisdier in je terminal. Broed een mysterieus ei uit en zorg voor een nieuw huisdier,
van ei tot volwassen, getekend in de ronde stijl van Japanse ASCII-art.

ASCIIAnimal is een fork van [Termagotchi](https://github.com/ezeoleaf/termagotchi) van
[Eze Olea Figueroa](https://github.com/ezeoleaf), gebaseerd op v0.2.0. De oorspronkelijke geschiedenis,
naamsvermelding en MIT-licentie zijn behouden. Tot en met versie 0.4.3 heette het project TTYmagotchi.

De huidige versie is **0.8.5**.

## Wat het kan

**Je huisdier**

- Een geheimzinnig ei waarvan niemand weet wat erin zit, tot het uitkomt.
- Een lang leven met tien levensfasen; houd het lang genoeg vol en zie je huisdier veranderen.
- Getekend met tekens in de ronde stijl van Japanse ASCII-art, met een eigen karakter en een gezicht dat
  laat zien hoe het zich voelt.
- Levendig, ook als je niets doet; met een willekeurige naam uit de honderd meest gegeven Nederlandse
  voornamen.

**Verzorging**

- Voeren, spelen, slapen, wassen en verschonen, allemaal geanimeerd.
- Een eigen wil: bij Honger 0–10% weigert je huisdier eten met **Nee!**. Boven 60% energie weigert het te slapen.
- Slapen duurt echt tijd en geeft geleidelijk herstel. Je kunt het vroeg wakker maken; alleen de genoten rust telt.
- Een begraafplaats bewaart overleden huisdieren, ook nadat je met een nieuw ei begint.
- Gezondheid die afhangt van honger, overvoeren en hygiëne; goede zorg herstelt die weer, verwaarlozing
  laat zijn sporen na.

**Spelletjes**

- Acht eigen minispelletjes, van bal vangen en rennen tot zingen, tekenen en verstoppertje. Hoe beter je
  speelt, hoe groter de beloning.

**Bediening**

- Volledig met het toetsenbord: menu's met pijltjes en Enter, statusbalken per procent, een
  gebeurtenissenlog en de keuze om je diertje te laten doorleven of te pauzeren.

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
| g / Ctrl+G | Begraafplaats |
| h / Ctrl+H | Hulp en verzorgingstips |
| r / Ctrl+R | Opnieuw beginnen met een nieuw ei (met bevestiging) |
| q / Ctrl+C | Afsluiten: pauzeren of verder leven kiezen |

Op het statusscherm kies je een balk en druk je op Enter: Honger opent Voeren, Geluk opent Spelen,
Energie opent Slapen en Hygiëne de verzorging. Elk spelletje toont zijn eigen toetsen; Esc breekt een
spelletje af zonder beloning of energiekosten. De lettertoetsen openen menu’s; tijdens spelletjes gelden de toetsen van het spel.

## Spelregels

| Waarde | Betekenis |
|---|---|
| Honger | 0% is vol, 100% is uitgehongerd. Voer voordat het 90% bereikt. |
| Geluk | Speel spelletjes; de gezichtsuitdrukking wordt droeviger als dit daalt. |
| Gezondheid | Bij 0% sterft je huisdier. Overvoeren, honger en slechte hygiëne kosten gezondheid. |
| Energie | Slapen vult dit aan. Boven 60% weigert je huisdier te slapen. |
| Hygiëne | Netheid plus luier (fase 1–3) of borstelen (vanaf fase 4). |
| Herstel | Of de zorg goed genoeg is om gezondheid langzaam terug te winnen. |

Houd Geluk, Energie en hygiëne boven 40% en Honger onder 60%, dan herstelt je huisdier op normaal tempo
één gezondheidspunt per 24 minuten. Een luierongelukje kost in één keer 35 punten; borstelen loopt in
ongeveer zeven dagen van 100 naar 0. Bij Honger 0–10% is voeren geblokkeerd. Ook daarboven kan een te grote
portie gezondheid kosten. IJs en chocolade kosten bovendien 3 extra gezondheidspunten als het gewicht
na de maaltijd boven 70 gram ligt. Spelletjes helpen het gewicht te verlagen.

Het ei komt na 30 spelminuten uit. Daarna duurt *pas uitgekomen* 1 uur en 30 minuten,
*baby* 5 uur en *peuter* 8 uur. Na in totaal 15 speluren begint de fase *kleintje*.
Die duurt 16 uur, gevolgd door *kind* (1 dag), *prepuber* (2 dagen), *tiener* (3 dagen)
en *jongvolwassene* (3 dagen). Je dier is volwassen na in totaal 10 speldagen en 7 uur.
Bestaande huisdieren behouden hun leeftijd en de fase die ze al hebben bereikt.
Het tempo in Opties bepaalt hoe snel dat gaat: op 50% (standaard) duurt een speldag 24 uur en gaat Honger in acht uur van vol naar
uitgehongerd. Bij afsluiten met Ctrl+C kies je of je diertje **verder leeft** of **pauzeert**.
Bij verder leven telt de tijd dat het spel gesloten is mee, met het opgeslagen tempo.
Er hoeft geen achtergrondproces te blijven draaien: die tijd wordt bij terugkomst verwerkt.
Slapen duurt bij normaal tempo 30 minuten, 2, 6 of 8 uur; de ingestelde snelheid schaalt die tijden mee.
Tijdens het slapen blijft het dier met gesloten ogen en Zzz bewegen en zie je de resterende tijd.
Andere verzorging wacht tot het wakker is; met **z** open je het slaapmenu om het eerder wakker te maken.
Gezondheid herstelt alleen als de behoeften voldoende zijn verzorgd: slapen voorkomt geen schade door
honger of vuil. Bij pauzeren blijven leeftijd, behoeften en resterende slaaptijd gelijk tot de volgende sessie. Esc of Annuleren
in de afsluitvraag brengt je terug naar het spel.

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

**[0.8.5](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.5)** Het ei komt na 30 spelminuten uit. Ook de fasen pas uitgekomen, baby en peuter duren langer. Bestaande dieren behouden hun bereikte fase.

**[0.8.4](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.4)** Een eigen menustarter met terminalkeuze en ondersteuning voor het programma-icoon in de taakbalk.

**[0.8.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.3)** Bijgewerkt programma-icoon met een gecorrigeerde blik van de kat.

**[0.8.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.2)** Nieuw programma-icoon in alle Linux-pakketten.

**[0.8.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.1)** Lager CPU-gebruik bij grote huisdieren:
alleen gewijzigde beelden worden opnieuw getekend en rustige menu’s stoppen met voortdurend verversen.
De bestaande tekeningen, animatietiming en spelklok blijven behouden.

**[0.8.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.0)** Echt slapen met geleidelijk herstel, voer weigeren bij Honger 0–10%,
gezondheidsschade door snoep bij overgewicht, een blijvende begraafplaats, letterbediening en een kortere
hulpbalk. Tien groeifasen met een sneller begin en langere latere fasen, tot volwassen op speldag 10.
Deze ideeën zijn afzonderlijk uitgewerkt binnen ASCIIAnimal, geïnspireerd op de verbeteringen van
[Termagotchi](https://github.com/ezeoleaf/termagotchi/pull/9); er is geen rechtstreekse merge uitgevoerd.

**[0.7.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.7.0)** Beveiligde opslag, afscherming van testdiertjes en bij
afsluiten kiezen of je diertje pauzeert of verder leeft.

**[0.6.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.2)** De borstel is weer
te zien en het voer gaat nu echt de mond in.

**[0.6.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.1)** Een van de huisdieren
ziet er in zijn jongste stadia netter uit.

**[0.6.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.0)** Een levendiger huisdier:
het beweegt in rust op zijn eigen manier, knippert geleidelijk en eet zijn voer echt op.

**[0.5.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.1)** Het juiste versienummer
bij installeren met `go install`.

**[0.5.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.0)** TTYmagotchi heet voortaan
ASCIIAnimal. Het nieuwe pakket vervangt het oude en je huisdier verhuist automatisch mee.

**[0.4.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.3)** Na een volle maaltijd
blijft je huisdier een tijdje verzadigd, zonder spelletjes gaat het zich langzaam vervelen, en een
duidelijker programma-icoon.

**[0.4.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.2)** Eerlijkere verzorging:
je huisdier laat zien wat eraan scheelt en wordt steeds droeviger voordat het in gevaar komt; niet voeren
wordt hard afgestraft, een vies huisdier wordt langzaam ziek, en bij overlijden zie je waaraan.

**[0.4.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.1)** Het speltempo is
instelbaar tussen 40% en 60%, zodat een huisdier opgroeien echt dagen geduldige zorg vraagt.

**[0.4.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.0)** Alles opnieuw getekend in
de stijl van Japanse ASCII-art, met veel meer en vloeiendere animaties bij rust, slapen en verzorging, en een
eigen programma-icoon. De pakketten installeren de benodigde lettertypen mee.

**[0.3.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.3.2)** Eerste uitgave van de fork
met native pakketten voor Arch, Debian/Ubuntu en Fedora: tien levensfasen, acht minispelletjes,
verzorging en vijf talen.

## Ontwikkelen

```sh
make build
go test -race ./...
go vet ./...
python3 scripts/smoke_test.py bin/asciianimal egg nl
```

Releases bouwt GitHub bij een tag `v<versie>`.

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
