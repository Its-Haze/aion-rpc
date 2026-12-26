# Read what the game writes, and never touch the game

**Status**: accepted

Aion 2 runs an anti-cheat. The app must never do anything that looks like a cheat, whatever the data would be worth.

The game writes a log while it runs. It says when a character is picked, which map is loaded and when a level is gained. That covers everything the presence needs about where the player is. `internal/gamelog` follows that file.

These are ruled out:

- Opening a handle on the game's process, for any reason. `internal/process` reads the names in the process list and nothing more.
- Reading memory, injecting code, or hooking input or graphics.
- Writing to any file the game owns.
- Reading the other files beside the log. Some hold account ids or login tokens, and the app has no use for either.

Capturing network traffic was considered. It would name the character at once, but it needs a driver and administrator rights, and it breaks whenever the protocol changes. It is not in the app.

**Consequences**: the log has no names, so the character comes from somewhere else. See ADR-0006. A patch can also rename log lines. The app then falls back to showing only that the game is running, and the Home screen says the log can't be read if it is gone.

Map numbers become names in `internal/world/maps.json`. An unlisted map shows an activity and never its number.
