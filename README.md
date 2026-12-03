# ASCIIAnimal

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal-icoon">

Een geanimeerd virtueel huisdier in je terminal. Broed een mysterieus ei uit en zorg voor een nieuw huisdier,
van ei tot volwassen, getekend in de ronde stijl van Japanse ASCII-art.

ASCIIAnimal is een fork van [Termagotchi](https://github.com/ezeoleaf/termagotchi) van
[Eze Olea Figueroa](https://github.com/ezeoleaf), gebaseerd op v0.2.0. De oorspronkelijke geschiedenis,
naamsvermelding en MIT-licentie zijn behouden. Tot en met versie 0.4.3 heette het project TTYmagotchi.

De huidige versie is **0.7.0**.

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
- Een eigen wil: zit je huisdier vol, dan protesteert het met **Nee!** en vertelt het wat toch voeren aan
  gezondheid kost; jij beslist of je doorzet. Is het nog niet moe, dan weigert het te slapen.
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
| Esc / Ctrl+S | Terug naar Status |
| Ctrl+F | Voeren |
| Ctrl+P | Spelen |
| Ctrl+L | Slapen |
| Ctrl+Y | Verzorging |
| Ctrl+O | Opties: taal en tempo |
| Ctrl+E | Gebeurtenissen |
| Ctrl+H | Hulp en verzorgingstips |
| Ctrl+R | Opnieuw beginnen met een nieuw ei (met bevestiging) |
| Ctrl+C | Afsluiten: pauzeren of verder leven kiezen |

Op het statusscherm kies je een balk en druk je op Enter: Honger opent Voeren, Geluk opent Spelen,
Energie opent Slapen en Hygiëne de verzorging. Elk spelletje toont zijn eigen toetsen; Esc breekt een
spelletje af zonder beloning of energiekosten.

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
ongeveer zeven dagen van 100 naar 0. Overvoeren kost altijd gezondheid: vol zit je huisdier bij Honger 0,
en dan kies je zelf tussen **Stoppen met voeren** en **Toch voeren**.

De levensfasen volgen gesimuleerde speldagen: ei (dag 0), kuiken (1), baby (2), peuter (3), jong (4),
kind (5), voortiener (7), tiener (9), adolescent (12) en volwassen (14). Het tempo in Opties bepaalt hoe
snel dat gaat: op 50% (standaard) duurt een speldag 24 uur en gaat Honger in acht uur van vol naar
uitgehongerd. Bij afsluiten met Ctrl+C kies je of je diertje **verder leeft** of **pauzeert**.
Bij verder leven telt de tijd dat het spel gesloten is mee, met het opgeslagen tempo.
Er hoeft geen achtergrondproces te blijven draaien: die tijd wordt bij terugkomst verwerkt.
Bij pauzeren blijven leeftijd en behoeften gelijk tot de volgende sessie. Esc of Annuleren
in de afsluitvraag brengt je terug naar het spel.

Je huisdier en instellingen staan versleuteld en met integriteitscontrole in
`~/.config/asciianimal/config.yml`. Handmatig gewijzigde saves worden geweigerd;
het spel begint dan niet stilzwijgend opnieuw. Maak voor herstel altijd een back-up van
**config.yml én .save-key samen**. Verwijder of wijzig de sleutel niet. Oudere versies kunnen deze beveiligde save niet lezen.

Een bestaande leesbare save wordt bij de eerste keer opslaan eenmalig overgenomen,
met een kopie in `config.yml.legacy-backup`. Ook een save van TTYmagotchi of het
originele Termagotchi wordt overgenomen; het origineel blijft ongewijzigd.
De beveiliging blokkeert eenvoudig waarden aanpassen in YAML. Iemand die het programma
of de sleutel op zijn eigen computer bewust aanpast, kan een lokaal spel nog omzeilen.

## Taal

ASCIIAnimal is er in het Engels, Nederlands, Frans, Spaans en Duits. Kies een andere taal via **Opties**
(Ctrl+O); de keuze geldt meteen en wordt met je huisdier bewaard.

## Wat er nieuw is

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

> **Let op, spoilers:** de voorbeeldmodus, de generatoren in `scripts/` en de overzichten in `docs/gallery`
> laten zien wat er uit het ei kan komen en hoe het opgroeit. Wil je de verrassing bewaren, speel dan eerst.

`asciianimal --preview` toont elke tekening en animatie zonder je eigen huisdier te openen: 1–5, ↑/↓, ←/→ en
Tab of Enter kiezen wat je ziet, Spatie pauzeert, C wisselt tussen compact en gedetailleerd, Esc of Q sluit af.
De tekeningen komen uit de generatoren `scripts/aa_*.py`; `scripts/aa_alt_go.py` maakt daaruit de alternatieve
houdingen, `scripts/aa_preview.py` toont een ontwerp op het terminalraster en `scripts/make_icon.py` maakt het
programma-icoon. `scripts/render_gallery.py` vernieuwt de overzichten in docs/gallery. Releases bouwt GitHub bij
een tag `v<versie>`.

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
