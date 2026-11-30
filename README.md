# ttymagotchi

<img src="packaging/icons/ttymagotchi-256.png" width="64" alt="ttymagotchi-icoon">

Een geanimeerd virtueel huisdier in je terminal. Broed een mysterieus ei uit en zorg voor een kat, hond,
konijn, cavia of pinguïn, van kuiken tot volwassen dier, getekend in de ronde stijl van Japanse ASCII-art.

ttymagotchi is een fork van [Termagotchi](https://github.com/ezeoleaf/termagotchi) van
[Eze Olea Figueroa](https://github.com/ezeoleaf), gebaseerd op v0.2.0. De oorspronkelijke geschiedenis,
naamsvermelding en MIT-licentie zijn behouden.

![Vijf huisdieren en al hun uitdrukkingen](docs/gallery/character-review.png)

De huidige versie is **0.4.0**.

## Wat het kan

**Huisdieren**

- Vijf diersoorten in de stijl van de bekende "sad cat": kat, hond, konijn (met één hangoor), cavia en
  Tux, de Linux-pinguïn. Elk dier groeit door tien levensfasen, van een gedeeld mysterieus ei tot volwassen.
- Elk stadium is apart getekend en groeit mee: oren, poten, staart en lijf veranderen per leeftijd.
- Zes uitdrukkingen voor geluk, van lachende ogen tot tranen, ook zichtbaar tijdens verzorging.
- Levendig in rust: knipperen, kwispelen, een staart die wipt, een oor dat vanuit de knik doorbuigt,
  waggelen en snuffelen. Jonge dieren wiebelen, moe gaan ze gapen.
- Een willekeurige naam uit de honderd meest gegeven Nederlandse voornamen.

**Verzorging**

- Voeren met het eten bij de mond, en een duidelijk geanimeerd **Nee!** als je huisdier vol zit of nog
  niet moe is. Bij "nee" schudt de kop, of draait het gezicht weg, zonder dat het lijf breekt.
- Slapen in een echte slaaphouding: de kat ligt opgerold, de hond met zijn kop op de poten, het konijn
  met het oor plat over de rug, de cavia ingezakt en Tux ineengedoken. Ze ademen zichtbaar, met Zzz.
- Wassen in een teil met sop, borstelen in streken van boven naar beneden en luiers verschonen.
- Gezondheid die afhangt van honger, overvoeren en hygiëne; goede zorg herstelt die weer.

**Spelletjes**

- Acht eigen minispelletjes, van bal vangen en rennen tot zingen, tekenen en verstoppertje. Hoe beter je
  speelt, hoe groter de beloning.

**Bediening**

- Volledig met het toetsenbord: menu's met pijltjes en Enter, statusbalken per procent, een
  gebeurtenissenlog en voortgang die doorloopt terwijl je weg bent.
- Een instelbaar tempo, van een week tot vijf minuten voor een volle maag.
- Een voorbeeldmodus (`ttymagotchi --preview`) om elk dier, elke fase, stemming en animatie te bekijken
  zonder je eigen huisdier te openen.

## Installeren

Download het pakket voor jouw distributie bij de nieuwste
[release](https://github.com/rene-timmermans/ttymagotchi/releases/latest). Je pakketbeheerder installeert
alles wat ttymagotchi nodig heeft automatisch mee, ook de lettertypen waarin de dieren getekend zijn
(DejaVu Sans Mono, Noto Sans CJK en Noto Color Emoji). Daarna staat ttymagotchi in het menu (Spellen),
of start je het in een terminal met `ttymagotchi`.

Voer het installatiecommando uit in de downloadmap en vervang `<versie>` door het versienummer op het pakket.

| Distributie | Installeren | Verwijderen |
|---|---|---|
| Arch Linux, SteamOS, Manjaro, EndeavourOS | `sudo pacman -U ./ttymagotchi-<versie>-1-x86_64.pkg.tar.zst` | `sudo pacman -R ttymagotchi` |
| Debian 13, recente Ubuntu | `sudo apt install ./ttymagotchi_<versie>-1_amd64.deb` | `sudo apt remove ttymagotchi` |
| Fedora | `sudo dnf install ./ttymagotchi-<versie>-1.x86_64.rpm` | `sudo dnf remove ttymagotchi` |

De pakketten zijn voor **x86-64 / amd64** en worden bij iedere release gebouwd, geïnstalleerd en getest.
Gebruik `apt`, `dnf` of `pacman` zoals hierboven: een kale `dpkg -i` installeert de lettertypen niet mee.
Controleer downloads met `sha256sum -c SHA256SUMS`.

**Zonder installatie**, bijvoorbeeld op een Steam Deck, werkt het losse programma uit het archief
`ttymagotchi-<versie>-linux-amd64.tar.gz`:

```sh
tar xzf ttymagotchi-<versie>-linux-amd64.tar.gz
install -Dm755 ttymagotchi-<versie>/bin/ttymagotchi ~/.local/bin/ttymagotchi
```

Installeer dan zelf de lettertypen, bijvoorbeeld `sudo pacman -S ttf-dejavu noto-fonts-cjk noto-fonts-emoji`.
Terminals gebruiken ze vanzelf voor tekens die hun eigen lettertype mist.

**Vanuit de broncode** (Go 1.24 of nieuwer): `make build` en daarna `./bin/ttymagotchi`, of
`go install github.com/rene-timmermans/ttymagotchi/cmd/ttymagotchi@latest`.

## Gebruik

Start `ttymagotchi` in een terminal; `ttymagotchi --version` toont de versie. Maak het venster groot voor
de gedetailleerde tekeningen; in een klein venster tekent ttymagotchi compacte versies.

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
| Ctrl+C | Opslaan en afsluiten |

Op het statusscherm kies je een balk en druk je op Enter: Honger opent Voeren, Geluk opent Spelen,
Energie opent Slapen en Hygiëne de verzorging. Elk spelletje toont zijn eigen toetsen; Esc breekt een
spelletje af zonder beloning of energiekosten.

In de **voorbeeldmodus** kies je met 1–5 een dier, met ↑/↓ een levensfase, met ←/→ een stemming en met
Tab of Enter een animatie. Spatie pauzeert, F kiest ander eten, T maakt moe, C wisselt tussen compact en
gedetailleerd, Page Up/Down scrollt en Esc of Q sluit af. Je eigen huisdier blijft onaangeroerd.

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
uitgehongerd; op 100% duurt een speldag 15 minuten. Tijd waarin je weg bent telt mee, met het opgeslagen tempo.

Je huisdier en instellingen staan in `~/.config/ttymagotchi/config.yml`. Een bestaande Termagotchi-save wordt
bij de eerste start overgenomen; het origineel blijft ongewijzigd.

## Taal

ttymagotchi is er in het Engels, Nederlands, Frans, Spaans en Duits. Kies een andere taal via **Opties**
(Ctrl+O); de keuze geldt meteen en wordt met je huisdier bewaard.

## Wat er nieuw is

**[0.4.0](https://github.com/rene-timmermans/ttymagotchi/releases/tag/v0.4.0)** Alle dieren opnieuw getekend
in de stijl van Japanse ASCII-art, met een echte slaaphouding en ademhaling, een teil met sop, borstelen in
streken, een geanimeerde luierwissel, lachende ogen en een eigen programma-icoon. De pakketten installeren
de benodigde lettertypen mee.

**[0.3.2](https://github.com/rene-timmermans/ttymagotchi/releases/tag/v0.3.2)** Eerste uitgave van de fork
met native pakketten voor Arch, Debian/Ubuntu en Fedora: vijf diersoorten, tien levensfasen, acht
minispelletjes, verzorging en vijf talen.

Overzichten van alle tekeningen en animaties staan in [docs/gallery](docs/gallery): onder meer de
[complete atlas](docs/gallery/all-art.png), de [groeifasen](docs/gallery/growth-review.png) en
[bewegende voorbeelden](docs/gallery/behaviours.gif).

## Ontwikkelen

```sh
make build
go test -race ./...
go vet ./...
python3 scripts/smoke_test.py bin/ttymagotchi egg nl
```

De tekeningen komen uit de generatoren `scripts/aa_<dier>.py`; `scripts/aa_alt_go.py` maakt daaruit de
alternatieve houdingen (slapen, ademen, de oorknik van het konijn), `scripts/aa_preview.py` toont een ontwerp
op het terminalraster en `scripts/make_icon.py` maakt het programma-icoon. `scripts/render_gallery.py`
vernieuwt de overzichten in docs/gallery. Releases bouwt GitHub bij een tag `v<versie>`.

## Licentie

ttymagotchi is vrije software onder de [MIT-licentie](LICENSE), overgenomen van Termagotchi, inclusief de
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
- De tekenstijl is geïnspireerd op de Japanse ASCII-art-traditie, waaronder de bekende "sad cat" en
  [ASCII art style cat van noriko](https://store.line.me/stickershop/product/15658844/en); alle tekeningen
  in ttymagotchi zijn eigen werk.
- De makers van [tview](https://github.com/rivo/tview), [tcell](https://github.com/gdamore/tcell),
  [uniseg](https://github.com/rivo/uniseg) en [yaml.v3](https://github.com/go-yaml/yaml).
