# ASCIIAnimal

[Nederlands](README.md) · **English**

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal icon">

Care for a virtual pet in your terminal, drawn in the style of Japanese ASCII art.
Play using the keyboard and discover how your pet responds to you.

## What it can do

**Care and play**

- Check the status screen to see what your pet needs. Brushing, washing, feeding and sleeping each have their own ASCII animation. A roomy terminal window lets you see even the small movements.
- Play a minigame with your pet. The event log lets you look back at what happened.

**At your own pace**

- Your pet keeps living when you quit. In **Options**, you can change the speed and set a pause for the next time you quit. Each pause costs one life. The option turns off when you resume.
- Play in English, Dutch, French, Spanish or German. Your language choice and settings are saved with your pet.

**Controls**

- Use the arrow keys to navigate and Enter to choose. Press **f** to feed your pet, **p** to play or **h** for help and care tips.

<details>
<summary>All keyboard shortcuts</summary>

| Key | Action |
|---|---|
| s / Esc / Ctrl+S | Back to Status |
| f / Ctrl+F | Feed |
| p / Ctrl+P | Play |
| z / Ctrl+L | Sleep |
| y / Ctrl+Y | Care |
| o / Ctrl+O | Options for language, speed and pausing |
| e / Ctrl+E | Events |
| h / Ctrl+H | Help and care tips |
| r / Ctrl+R | Start again (with confirmation) |
| q / Ctrl+C | Save and quit |

</details>

<details>
<summary>Back up or transfer your pet</summary>

Your pet and settings are stored with encryption and integrity checks in
`~/.config/asciianimal/config.yml`. Manually modified saves are rejected;
the game does not silently start over. For recovery, always back up
**config.yml and .save-key together**. Do not delete or change the key. Versions before 0.7 cannot read this protected save.

An existing readable save is migrated once on the first save,
with a copy kept in `config.yml.legacy-backup`. Saves from TTYmagotchi or the
original Termagotchi are also migrated; the original stays unchanged.
This protection blocks simple YAML value edits. Someone who deliberately modifies the program
or key on their own computer can still bypass a local game.

</details>

## Installation

Download the package for your Linux distribution from the [latest release](https://github.com/rene-timmermans/ASCIIAnimal/releases/latest).
The packages are for **x86-64 (amd64)**. Your package manager also installs the fonts used for the drawings.
Open a terminal in your downloads folder. The filenames below are for version **0.9.1**.

| Distribution | Install | Uninstall |
|---|---|---|
| Arch Linux, SteamOS, Manjaro, EndeavourOS | `sudo pacman -U ./asciianimal-0.9.1-1-x86_64.pkg.tar.zst` | `sudo pacman -R asciianimal` |
| Debian 13 and Ubuntu (tested on 24.04 LTS) | `sudo apt install ./asciianimal_0.9.1-1_amd64.deb` | `sudo apt remove asciianimal` |
| Fedora | `sudo dnf install ./asciianimal-0.9.1-1.x86_64.rpm` | `sudo dnf remove asciianimal` |

Open **ASCIIAnimal** from the **Games** menu, or type `asciianimal` in your terminal.
Already have TTYmagotchi installed? The new package replaces the old one and carries your pet over.

<details>
<summary>Run the standalone program, for example on a Steam Deck</summary>

Extract the Linux archive and start the game from the extracted directory.

```sh
tar -xzf asciianimal-0.9.1-linux-amd64.tar.gz
./asciianimal-0.9.1/bin/asciianimal
```

This version needs DejaVu Sans Mono, Noto Sans CJK and Noto Color Emoji. On Arch, install them with
`sudo pacman -S ttf-dejavu noto-fonts-cjk noto-fonts-emoji`. To put the program in your personal bin directory,
run `install -Dm755 asciianimal-0.9.1/bin/asciianimal ~/.local/bin/asciianimal`.

</details>

<details>
<summary>Choose a terminal for the menu launcher</summary>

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

</details>

<details>
<summary>Verify downloads or build from source</summary>

Download `SHA256SUMS` to the same folder as your package. Run `sha256sum --ignore-missing -c SHA256SUMS` to check the files you downloaded.

To build the game with Go 1.24 or newer, run these commands from the project directory.

```sh
make build
./bin/asciianimal
```

You can also install it with `go install github.com/rene-timmermans/asciianimal/cmd/asciianimal@latest`.
For development checks, run `go test -race ./...`, `go vet ./...` and `python3 scripts/smoke_test.py bin/asciianimal`.

</details>

## What's new

**[0.9.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.9.1)** Improved game controls.

**[0.9.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.9.0)** Set a one-time pause in Options. The highlighted hunger time now follows the selected game speed.

**[0.8.5](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.5)** Minor gameplay adjustments.

**[0.8.4](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.4)** A dedicated menu launcher with terminal selection and application identity for the taskbar icon.

**[0.8.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.3)** Updated application icon with corrected eye alignment.

**[0.8.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.2)** New application icon in all Linux packages.

**[0.8.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.1)** Lower CPU usage by redrawing the terminal less often.

**[0.8.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.8.0)** New keyboard shortcuts, a more compact help bar and gameplay improvements. Inspired by improvements in [Termagotchi](https://github.com/ezeoleaf/termagotchi/pull/9).

**[0.7.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.7.0)** Protected saves, isolation of test pets and
the choice to pause your pet or let it keep living when quitting.

**[0.6.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.2)** Fixed several animation glitches.

**[0.6.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.1)** Refined one of the drawings.

**[0.6.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.6.0)** Smoother animations.

**[0.5.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.1)** The correct version number
when installed with `go install`.

**[0.5.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.5.0)** TTYmagotchi is now called
ASCIIAnimal. The new package replaces the old one and your pet moves across automatically.

**[0.4.3](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.3)** Gameplay adjustments and a clearer application icon.

**[0.4.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.2)** Clearer feedback on the status screen and in the event log.

**[0.4.1](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.1)** Updated the game speed settings and help text.

**[0.4.0](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.4.0)** Redrawn ASCII art, smoother animation and a dedicated application icon. The packages install the required fonts.

**[0.3.2](https://github.com/rene-timmermans/ASCIIAnimal/releases/tag/v0.3.2)** First release with Linux packages for Arch, Debian/Ubuntu and Fedora. The game is available in five languages.

## Licence

ASCIIAnimal is free software under the [MIT licence](LICENSE). It builds on version 0.2.0 of
[Termagotchi](https://github.com/ezeoleaf/termagotchi) by Eze Olea Figueroa. Copyright (c) 2025 Eze Olea Figueroa.

<details>
<summary>Acknowledgements</summary>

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

</details>
