# Which character is being played

**Status**: accepted

The game's log says that a character was picked, but not which one. Showing the wrong character puts a name on someone's profile next to something they are not doing, so the app wants proof where it can get it.

The app looks for proof, in this order:

1. The user's own choice, from the window or the tray. Nothing overrules it until the next pick.
2. The answer already given for this same pick, in case the app was restarted.
3. The settings files Steam keeps, one per character with its number in the file name. The game reads the picked character's file three to seven seconds before the pick is logged, and the app looks only at when each was last read. Files all read at once mean a scan, which proves nothing.
4. The portrait files the game saves. Exactly one character's portrait has to be saved in the few seconds before the pick. Two different ones mean the player was browsing.

After a login from the character list without proof, the app shows the character played last and says so in the window, where one click changes it. Asking at every login was the first version, and it left the presence without a character most of the time.

After a switch while playing, the character played last is the one answer that must be wrong. Without proof the app asks, and the presence shows the place and the activity without a character until it knows.

Every in-game switch seen so far saved a portrait about three seconds before the pick. Logging in from the character list often saves none. A character may have no settings file yet, and Windows can be set not to record when files are read, so neither source is enough alone. The game's save files are encrypted and left alone.

Reading Questlog's files was built and then taken out. The app has to work on its own, whatever else is installed.

A character the user has not added yet is added by the app. The portrait's file name holds the server and character numbers, and the official site accepts those, so there is no name to mix up. A character the user removed is never added back this way, so removing one keeps it off the profile.

On a pick, the previous character is dropped before anything is looked up, so its details never appear on the new one.

**Consequences**: someone who logs in on another character shows the wrong one until they change it or switch in game.
