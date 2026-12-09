# ASCIIAnimal

[Nederlands](README.md) · **English**

<img src="packaging/icons/asciianimal-256.png" width="64" alt="ASCIIAnimal icon">

Care for a virtual pet in your terminal, drawn in the style of Japanese ASCII art.
Play at your own pace using the keyboard.

ASCIIAnimal is a fork of [Termagotchi](https://github.com/ezeoleaf/termagotchi) by
[Eze Olea Figueroa](https://github.com/ezeoleaf), based on v0.2.0. The original history,
attribution and MIT licence are preserved. Up to and including version 0.4.3, the project was called TTYmagotchi.

The current version is **0.8.5**.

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
| h / Ctrl+H | Help and care tips |
| r / Ctrl+R | Start again (with confirmation) |
| q / Ctrl+C | Quit: choose to pause or keep living |

Use the arrow keys to navigate the menus and Enter to select an option.
Press **h** to open the in-game help.

## Saving and quitting

When you quit, choose whether to pause or let the game continue while the window is closed.
Your choice takes effect when you next open the game.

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

## Development

```sh
make build
go test -race ./...
go vet ./...
python3 scripts/smoke_test.py bin/asciianimal
```

GitHub builds releases from a `v<version>` tag.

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
