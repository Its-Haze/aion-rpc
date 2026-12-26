# The Discord connection waits for the game

**Status**: accepted

There is no presence worth showing without Aion 2 running, so there is no reason to hold a Discord connection open without it. If the app connected as soon as Discord was up, closing the game could leave the last presence on the user's profile.

`DiscordSupervisor` takes a `GameDetector`, which `GameSource` satisfies. The game has to be running before it connects, and `IsConnected()` reports false the moment the game is gone. The Supervisor's normal handling of a lost connection then disconnects and goes back to waiting.

**Consequences**: the presence loop logs once, not on every poll, when the game is running but Discord isn't reachable yet.

The gate makes two `IsRunning` calls, one for the game and one for Discord, because `Checker.IsRunning` answers "any of these".
