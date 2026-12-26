# Aion RPC

Discord Rich Presence for Aion 2, driven by the log the game writes on the user's own PC.

This glossary is this project's alone. `league-rpc` and `valorant-rpc` are sibling applications
with their own glossaries, and a term defined there says nothing here even where the code was copied.

## Language

**Game log**:
The file Aion 2 writes while it runs, one per launch. `internal/gamelog` follows the newest one. It says what the player does and never who they are. See [ADR-0004](./docs/adr/0004-read-what-the-game-writes.md).
_Avoid_: breadcrumb file, app log (that is the one Aion RPC writes)

**Session**:
What the game log says so far about the running game: the phase, the map, the pick and the level. Replaying a log from the top gives the same Session as following it live.

**Phase**:
How far the player is: starting, character select, or in the game.
_Avoid_: context (below)

**Pick**:
A character entering the world, from the character list or by switching. A reconnect logs the same line but is not a pick.
_Avoid_: login, character change

**Place**:
One map with its name and kind, from `internal/world/maps.json`. Difficulty versions of a dungeon are the same place, so moving between them does not restart the timer.
_Avoid_: map id (the raw number, which is never shown to anyone)

**Zone**:
The name of a place as the user sees it, and the `{zone}` token.

**Context**:
The situation a presence is built for, which is what the Display screen calls it. Derived from the phase and the place by `State.PhaseContext()`. The strings are config keys, defined in `pkg/types/session.go`, and a frontend test keeps `presenceContexts.ts` equal to them.
_Avoid_: phase, mode

**Activity**:
The plain sentence for what the player is doing, such as "In a dungeon". It is safe at every privacy level.

**Parts**:
The five choices that make up a presence: large image, small image, first line, second line and timer.
_Avoid_: style, theme (that is the app's light and dark look)

**Template**:
Text with `{tokens}` in it. A line whose tokens are all empty is left out.

**Privacy level**:
Open, discreet or private. Each hides what the one before it hides and more. Hidden values are removed before a presence is built, so no choice or template can show them.

**Character**:
One on the user's list, with its saved profile. The key is the server number and character number together, which is also how the game names its portrait files.

**Evidence**:
Proof of which character a pick was for. See [ADR-0006](./docs/adr/0006-which-character-is-being-played.md).

**Stranger**:
A character the evidence points at that the user has not added. The app adds it from the official site, or asks when it cannot.

**Lookup**:
Reading a public profile from the official site. See [ADR-0007](./docs/adr/0007-profiles-come-from-the-official-site.md).

**Updater**:
The single component responsible for every Discord presence send. It debounces rapid state changes into one send, then keeps resending on a heartbeat while that presence is current, with a faster burst right after each real change. Nothing else may touch the Discord connection. See [ADR-0001](./docs/adr/0001-updater-owns-the-heartbeat.md).
_Avoid_: RPCUpdater, presence manager

**App Update**:
The in-app self-update flow, which is a different thing from **Updater** above. App Update downloads a signed release binary and swaps it. Updater sends Discord presence. When both appear in one sentence, say "App Update" and "the presence Updater".
