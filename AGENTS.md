# Publication preference

For each future change, finish implementation and local verification, then ask the
user whether that change should be published/pushed. Do not push commits or tags,
create releases, or publish packages without their explicit consent for that change.
The initial fork (then named ttymagotchi, now ASCIIAnimal) and its first native package release were explicitly
authorized in the 25 November 2026 session; that authorization is not blanket consent
for later changes. `main` only accepts pull requests with green checks. Merging a new number in `VERSION` publishes a release
automatically, so ask first. Every version needs `docs/releases/<version>.md` and an entry in `CHANGELOG.md`. Local edits, tests and commits may proceed within the requested scope.

Preserve attribution to https://github.com/ezeoleaf/termagotchi and its MIT license.
Never commit personal pet saves, credentials, or generated local build directories.

# Public descriptions

Keep the README files, package descriptions and release notes spoiler-free. Describe gameplay
changes in general terms. Let players discover the timings, stages, characters and outcomes in
the game. Keep gameplay screenshots and galleries out of the public introductions.

# Local builds

Keep `bin/asciianimal` suitable for normal play: build it without `-race`.
Put race-instrumented test executables in a separate path under the workspace
(e.g. `.work/asciianimal-race`) so they cannot replace the normal local game.
