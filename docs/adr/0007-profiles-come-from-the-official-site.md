# Character profiles come from the official site

**Status**: accepted

Class, level, combat power, legion and portrait are on a character's public page on the official Aion 2 site. `internal/aionapi` reads them there.

- The app asks only for names the user searches, characters on the user's list, and a new character the player switched to.
- It refreshes a profile at most once every half hour, and only for the character in play.
- Requests carry nothing about the user or their PC.
- A failed request keeps the last good profile.
- One setting turns all of it off, and then no request is made at all.

Character names are never written to the app's own log, because logs get pasted into bug reports. Errors from `internal/aionapi` leave out the address for the same reason.

**Consequences**: the site updates on its own schedule, so combat power can be old. The level from the game's log wins when it is higher.

This is the site's own data feed and not a published API. It can change without notice, and the app has to keep working without it.
