# ASCIIAnimal

[Nederlands](README.md) · **English**

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal icon">

An animated virtual pet in your terminal. Hatch a mysterious egg and care for a new pet,
from egg to adult, drawn in the rounded style of Japanese ASCII art.

ASCIIAnimal is a fork of [Termagotchi](https://github.com/ezeoleaf/termagotchi) by
[Eze Olea Figueroa](https://github.com/ezeoleaf), based on v0.2.0. The original history,
attribution and MIT licence are preserved. Up to and including version 0.4.3, the project was called TTYmagotchi.

The current version is **0.8.5**.

## What it does

**Your pet**

- A mysterious egg: nobody knows what is inside until it hatches.
- A long life with ten stages; keep caring for your pet and watch it change.
- Drawn with characters in the rounded style of Japanese ASCII art, with a personality of its own
  and a face that shows how it feels.
- Lively even when you do nothing, with a random name from the hundred most popular Dutch first names.

**Care**

- Feeding, playing, sleeping, washing and nappy changes, all animated.
- A mind of its own: at 0–10% Hunger, your pet refuses food with **No!**. Above 60% Energy, it refuses to sleep.
- Sleeping takes real time and provides gradual recovery. You can wake your pet early; only the rest it actually had counts.
- A cemetery preserves deceased pets, even after you start again with a new egg.
- Health depends on hunger, overfeeding and hygiene; good care restores it, while neglect leaves its mark.

**Games**

- Eight original minigames, from catching a ball and running to singing, drawing and hide-and-seek.
  The better you play, the greater the reward.

**Controls**

- Fully keyboard-controlled: menus with arrow keys and Enter, percentage status bars, an event log
  and the choice to let your pet keep living or pause it.

## Installation

Download the package for your distribution from the latest
[release](https://github.com/rene-timmermans/ASCIIAnimal/releases/latest). Your package manager automatically
installs everything ASCIIAnimal needs, including the fonts used to draw the animals
(DejaVu Sans Mono, Noto Sans CJK and Noto Color Emoji). Then open ASCIIAnimal from the Games menu,
or run `asciianimal` in a terminal.

The menu launcher `asciianimal-launch` opens a separate terminal window. It follows the terminal selected
by `xdg-terminal-exec` when available, otherwise the KDE or GNOME setting, the `TERMINAL` variable,
or an available terminal. Konsole, Kitty, Foot, Alacritty and Xfce Terminal receive the ASCIIAnimal
icon or a separate window identity where supported. Other terminals keep their usual icon.
Use `ASCIIANIMAL_TERMINAL=kitty asciianimal-launch` to override the choice; the value is one executable
name or full path, without extra shell arguments. Running `asciianimal` still opens the game in
your current terminal.

Konsole on native Wayland may still appear under the terminal icon. In KDE, you can add a window rule
matching both Konsole and the `ASCIIAnimal` window title, and set its desktop file name to `asciianimal`.
This keeps the rule specific to the game. A separate taskbar icon depends on terminal and desktop support.

Run the installation command in your downloads folder and replace `<version>` with the version number on the package.

| Distribution | Install | Uninstall |
|---|---|---|
| Arch Linux, SteamOS, Manjaro, EndeavourOS | `sudo pacman -U ./asciianimal-<version>-1-x86_64.pkg.tar.zst` | `sudo pacman -R asciianimal` |
| Debian 13, recent Ubuntu | `sudo apt install ./asciianimal_<version>-1_amd64.deb` | `sudo apt remove asciianimal` |
| Fedora | `sudo dnf install ./asciianimal-<version>-1.x86_64.rpm` | `sudo dnf remove asciianimal` |

Already have TTYmagotchi installed? The ASCIIAnimal package replaces it automatically (pacman asks
whether to remove the old package; answer yes), and your pet moves across automatically.

Packages are for **x86-64 / amd64** and are built, installed and tested with every release.
Use `apt`, `dnf` or `pacman` as shown above: plain `dpkg -i` does not install the fonts.
Verify downloads with `sha256sum -c SHA256SUMS`.

**Without installation**, for example on a Steam Deck, use the standalone program in
`asciianimal-<version>-linux-amd64.tar.gz`:

```sh
tar xzf asciianimal-<version>-linux-amd64.tar.gz
install -Dm755 asciianimal-<version>/bin/asciianimal ~/.local/bin/asciianimal
```

Install the fonts yourself in that case, for example with `sudo pacman -S ttf-dejavu noto-fonts-cjk noto-fonts-emoji`.
Terminals automatically use them for characters missing from their own font.

**From source** (Go 1.24 or newer): `make build` followed by `./bin/asciianimal`, or
`go install github.com/rene-timmermans/asciianimal/cmd/asciianimal@latest`.

## Usage

Run `asciianimal` in a terminal; `asciianimal --version` shows the version. Enlarge the window for
the detailed drawings; in a small window, ASCIIAnimal draws compact versions.

| Key | Action |
|---|---|
| s / Esc / Ctrl+S | Back to Status |
| f / Ctrl+F | Feed |
| p / Ctrl+P | Play |
| z / Ctrl+L | Sleep |
| y / Ctrl+Y | Care |
| o / Ctrl+O | Options: language and speed |
| e / Ctrl+E | Events |
| g / Ctrl+G | Cemetery |
| h / Ctrl+H | Help and care tips |
| r / Ctrl+R | Start again with a new egg (with confirmation) |
| q / Ctrl+C | Quit: choose to pause or keep living |

On the status screen, choose a bar and press Enter: Hunger opens Feed, Happiness opens Play,
Energy opens Sleep and Hygiene opens Care. Each minigame shows its own keys; Esc cancels a game
without a reward or energy cost. Letter keys open menus; during minigames, the game's own controls apply.

## Game rules

| Value | Meaning |
|---|---|
| Hunger | 0% is full, 100% is starving. Feed before it reaches 90%. |
| Happiness | Play games; the face becomes sadder as this drops. |
| Health | At 0%, your pet dies. Overfeeding, hunger and poor hygiene reduce health. |
| Energy | Sleep restores this. Above 60%, your pet refuses to sleep. |
| Hygiene | Cleanliness plus nappies (stages 1–3) or brushing (from stage 4). |
| Recovery | Whether care is good enough to slowly regain health. |

Keep Happiness, Energy and Hygiene above 40% and Hunger below 60% to recover one health point
every 24 minutes at normal speed. A nappy accident costs 35 points at once; brushing drops
from 100 to 0 over about seven days. Feeding is blocked at 0–10% Hunger. Even above that,
an oversized portion can cost health. Ice cream and chocolate also cost 3 extra health points
if your pet weighs more than 70 grams after the meal. Games help reduce weight.

The egg hatches after 30 game minutes. The hatchling stage then lasts 1 hour and 30 minutes,
the baby stage lasts 5 hours, and the toddler stage lasts 8 hours. At a total age of 15 game hours,
the youngster stage begins. It lasts 16 hours, followed by child (1 day), preteen (2 days),
teen (3 days) and adolescent (3 days). Your pet reaches adulthood at 10 game days and 7 hours.
Existing pets keep their age and the stage they have already reached.
The speed in Options determines how quickly this happens: at 50% (the default), a game day lasts
24 hours and Hunger goes from full to starving in eight hours. When quitting with Ctrl+C, choose
whether your pet **keeps living** or **pauses**.
With continued living, time while the game is closed counts at the saved speed.
No background process needs to keep running: that time is processed when you return.
At normal speed, sleeping lasts 30 minutes, 2, 6 or 8 hours; the selected speed scales these durations.
While sleeping, your pet keeps moving with closed eyes and Zzz, and the remaining time is shown.
Other care waits until it wakes; press **z** to open the sleep menu and wake it early.
Health only recovers when its needs are sufficiently met: sleeping does not prevent damage from
hunger or dirt. When paused, age, needs and remaining sleep time stay unchanged until the next session.
Esc or Cancel in the quit prompt returns you to the game.

Your pet and settings are stored with encryption and integrity checks in
`~/.config/asciianimal/config.yml`. Manually modified saves are rejected;
the game does not silently start over. For recovery, always back up
**config.yml and .save-key together**. Do not delete or change the key. Versions before 0.7 cannot read this protected save.

An existing readable save is migrated once on the first save,
with a copy kept in `config.yml.legacy-backup`. Saves from TTYmagotchi or the
original Termagotchi are also migrated; the original stays unchanged.
This protection blocks simple YAML value edits. Someone who deliberately modifies the program
or key on their own computer can still bypass a local game.

## Language

ASCIIAnimal is available in English, Dutch, French, Spanish and German. Choose another language through
**Options** (Ctrl+O); it takes effect immediately and is saved with your pet.

## What's new

**[0.8.5](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.5)** The egg hatches after 30 game minutes. The hatchling, baby and toddler stages also last longer. Existing pets keep the stage they have reached.

**[0.8.4](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.4)** A dedicated menu launcher with terminal selection and application identity for the taskbar icon.

**[0.8.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.3)** Updated application icon with corrected eye alignment.

**[0.8.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.2)** New application icon in all Linux packages.

**[0.8.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.1)** Lower CPU use with large pets:
only changed frames are redrawn, and quiet menus stop refreshing continuously.
Existing drawings, animation timing and the game clock are preserved.

**[0.8.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.0)** Real sleeping with gradual recovery, food refusal at 0–10% Hunger,
health damage from sweets when overweight, a permanent cemetery, letter controls and a shorter help bar.
Ten growth stages with a quicker start and longer later stages, reaching adulthood on game day 10.
These ideas were developed separately within ASCIIAnimal, inspired by improvements in
[Termagotchi](https://github.com/ezeoleaf/termagotchi/pull/9); no direct merge was performed.

**[0.7.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.7.0)** Protected saves, isolation of test pets and
the choice to pause your pet or let it keep living when quitting.

**[0.6.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.2)** The brush is visible again,
and food now really enters the mouth.

**[0.6.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.1)** One pet looks tidier in its youngest stages.

**[0.6.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.0)** A livelier pet:
it moves in its own way while idle, blinks gradually and actually eats its food.

**[0.5.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.1)** The correct version number
when installed with `go install`.

**[0.5.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.0)** TTYmagotchi is now called
ASCIIAnimal. The new package replaces the old one and your pet moves across automatically.

**[0.4.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.3)** After a full meal,
your pet stays satisfied for a while; without games it gradually gets bored; and a clearer application icon.

**[0.4.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.2)** Fairer care:
your pet shows what is wrong and becomes increasingly sad before it is in danger; not feeding it is
strongly penalised, a dirty pet slowly gets ill, and the cause of death is shown.

**[0.4.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.1)** Adjustable game speed
between 40% and 60%, so raising a pet really takes days of patient care.

**[0.4.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.0)** Everything redrawn in
the style of Japanese ASCII art, with many more and smoother animations for idle time, sleep and care,
and a dedicated application icon. Packages install the required fonts.

**[0.3.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.3.2)** First release of the fork
with native packages for Arch, Debian/Ubuntu and Fedora: ten life stages, eight minigames,
care and five languages.

## Development

```sh
make build
go test -race ./...
go vet ./...
python3 scripts/smoke_test.py bin/asciianimal egg nl
```

GitHub builds releases for tags named `v<version>`.

## Licence

ASCIIAnimal is free software under the [MIT licence](LICENSE), inherited from Termagotchi, including
the original copyright notice: Copyright (c) 2025 Eze Olea Figueroa. For the original project,
visit the [upstream repository](https://github.com/ezeoleaf/termagotchi); Termagotchi's AUR and
Homebrew packages install that project, rather than this fork.

## Acknowledgements

- **Eze Olea Figueroa** for [Termagotchi](https://github.com/ezeoleaf/termagotchi): the original game,
  ASCII art and MIT-licensed foundation.
- Rene Timmermans for the direction of this fork and its extended care, animations and game design,
  developed with help from AI assistants.
- [Dutch First Names Database / Meertens Institute](https://nvb.meertens.knaw.nl/downloads/Top_eerste_voornamen_NL_2022.zip)
  for the 2022 first names.
- The drawing style is inspired by the Japanese ASCII art tradition and
  [noriko's ASCII art stickers](https://store.line.me/stickershop/product/15658844/en); all drawings
  in ASCIIAnimal are original work.
- The creators of [tview](https://github.com/rivo/tview), [tcell](https://github.com/gdamore/tcell),
  [uniseg](https://github.com/rivo/uniseg) and [yaml.v3](https://github.com/go-yaml/yaml).
