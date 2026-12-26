# Presence art lives in this repository

**Status**: accepted

Discord can show a picture from a web address. The app hands it addresses of files in `assets/` on the main branch, so new art needs no upload to Discord's developer portal and works with a user's own application id.

**Consequences**: renaming or deleting a file in `assets/` breaks the presence of every installed version that points at it. Add new files and keep old ones. `internal/discord/assets_test.go` fails when an address has no file behind it, and the live test checks that each one loads.

The class icons, place pictures and sample portrait are NCSOFT's own. Most come from the official Aion 2 sites and Steam page, and the rest of the dungeon pictures come from metabot.gg, which publishes the game client's art. Only use a picture for a named place when its source names that place. A place can have its own picture through `art` in `internal/world/maps.json`. There is no faction picture, because no official one was found.

Character portraits are the exception. They come from the official character site, which is the only place that has them.

The settings screens draw the same files from a copy bundled into the app, so previews work offline.
