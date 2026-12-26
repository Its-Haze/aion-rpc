# The Daemon never exits on connection loss

**Status**: accepted

Aion RPC is a background app. It starts with Windows or by hand, lives in the tray, and runs until the user quits it. Nobody should have to restart it because Aion 2 wasn't open yet, because Discord closed, or because they opened things in the wrong order.

So a closed game and an unreachable Discord are both normal states to wait through. `GameSource` looks for the game's process on a timer. The Connection Supervisor retries Discord forever with a pause between attempts. Neither returns an error that ends the app.

While the game is closed the app reads no log, asks no website and holds no Discord connection. It only looks at the list of running programs.

**Consequences**: `Daemon.Run` blocks until it is told to stop. `discord.Client.Connect` still makes one attempt per call, and the Supervisor is what repeats it.

Presence has two modes, shown and cleared. A grace period after the game closes was rejected, because the process list already gives the right answer.
