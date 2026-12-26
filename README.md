<div align="center">

<img src="assets/logo.png" width="15%" height="auto" alt="Aion RPC" />

<h1>Aion RPC</h1>

<p>A better Aion 2 Rich Presence for Discord.</p>

<p>
<a href="https://github.com/Its-Haze/aion-rpc/releases/latest"><img alt="Downloads" src="https://img.shields.io/github/downloads/Its-Haze/aion-rpc/total.svg?style=for-the-badge&color=A6E3A1&labelColor=11111B"></a>
<a href="https://github.com/Its-Haze/aion-rpc/stargazers"><img alt="Stargazers" src="https://img.shields.io/github/stars/Its-Haze/aion-rpc.svg?style=for-the-badge&color=F9E2AF&labelColor=11111B"></a>
<a href="https://github.com/Its-Haze/aion-rpc/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Its-Haze/aion-rpc?style=for-the-badge&color=CBA6F7&labelColor=11111B"></a>
<a href="https://github.com/Its-Haze/aion-rpc/blob/main/LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-7F849C?style=for-the-badge&labelColor=11111B"></a>
</p>

<h3><a href="https://github.com/Its-Haze/aion-rpc/releases/latest"><strong>Download for Windows &raquo;</strong></a></h3>

<p>
<a href="#installation">Installation</a>
&middot;
<a href="#-faq">FAQ</a>
</p>

</div>

Aion RPC puts your Aion 2 character on your Discord profile, with your class, your level and where you are in the game.
You choose what it shows.

> **Also playing League or Valorant?** [League RPC](https://github.com/Its-Haze/league-rpc) and [Valorant RPC](https://github.com/Its-Haze/valorant-rpc) work the same way, and you can run all three at once.

---

## What you can change

- **Pictures and text.** Click on any part of the status in the app and pick what you want there.
- **Your own text.** You can write the lines yourself, and use different ones for raids, the Abyss and the arena.
- **Privacy.** You can hide your name, or hide everything except what you're doing, like being in a dungeon.
- **Characters.** Your characters get added when you play them. If you switch character, the status switches too.

---

## Installation

### 📥 Getting Started
1. Head over to the [Releases Page](https://github.com/Its-Haze/aion-rpc/releases)
2. Download `aion-rpc-<version>-setup.exe` from the latest release (it's under Assets)
3. Run it and accept the Windows security popup if it shows up
4. Start Aion 2 and Discord, in whatever order you like
5. That's it! ✨

Closing the window keeps Aion RPC running in your system tray. Quit from there when you want it to stop.

### 🔄 Updating
You can update directly from the app. If you have **update notifications** enabled, you will see a notification that a new version is available.

Otherwise go to **About** → **Check for updates** and install from there.

---

## ❓ FAQ

### 🚫 Does it touch the game?
Nope! It reads the log file that Aion 2 writes, and checks if the game is running. It doesn't read the game's memory, inject anything or change any files. I can't promise what NCSOFT thinks about it though, so check their rules if you're worried. This is an independent open-source project and isn't affiliated with NCSOFT. The Aion 2 artwork belongs to them.

### 🛡️ Is this a virus? Why is Windows warning me?
No, and because it isn't code-signed. A certificate costs $100 a year, which is hard to justify for a free project, so Windows distrusts an installer it hasn't seen before. Click **More info**, then **Run anyway**, and whitelist it if Defender gets loud. The entire source code is public on GitHub, so review it or build it yourself.

### 🎭 How does it know which character I'm on?
The log says when you pick a character, but not which one. So the app checks which character's settings file the game just opened. It only looks at when the file was opened, not what's in it. If that doesn't work, it checks if the game just saved a portrait.

If it still can't tell, it shows the last character you played when you log in, and you can change it with one click. If you switched character while playing, it asks you. If you remove a character from the app, it won't be added again.

### 🌍 What leaves my PC?
Your status goes to Discord, without the things you've hidden. The app looks up your character's name on the official Aion 2 site, and you can turn that off. It also checks GitHub for updates.

There's a longer FAQ inside the app, under **FAQ**, for the questions you only run into once it's running.

---

## 🏗️ Build from Source
For the cool kids who want to build it themselves:

```powershell
# Clone and navigate
git clone https://github.com/Its-Haze/aion-rpc.git
cd aion-rpc

# Build
task build
```

You'll need Go, Node and [Task](https://taskfile.dev/). [CONTRIBUTING.md](CONTRIBUTING.md) has the rest.

---

## 💖 Support the project
Aion RPC is free, and it stays that way. No ads, no accounts, no feature locked behind a payment.
I build and maintain it in my spare time because I wanted it to exist.

If it's earned a spot in your startup folder and you'd like to chip in toward keeping it maintained,
there are two ways:

- [**GitHub Sponsors**](https://github.com/sponsors/Its-Haze) takes no cut, and does one-time or monthly.
- [**Ko-fi**](https://ko-fi.com/itshaze) needs no account, just a card or PayPal.

[![Support me on Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/O0N227CV0N)

Neither unlocks a feature. Supporters get a role in the [Discord](https://discord.haze.sh), and a star costs nothing at all.

---

## 📞 Contact and Support
Got questions? Join the [Discord Server](https://discord.haze.sh)
Feel free to open up Help tickets, or contact me directly on Discord (@haze.dev).

For issues related to the code, or project as a whole, please open an [issue on GitHub](https://github.com/Its-Haze/aion-rpc/issues). Before you do, hit **Copy diagnostics** on the app's Help screen and paste the result in. It gathers most of what I'd otherwise have to ask you for.

## Star History

<a href="https://www.star-history.com/?repos=Its-Haze%2Faion-rpc&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=Its-Haze/aion-rpc&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=Its-Haze/aion-rpc&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=Its-Haze/aion-rpc&type=date&legend=top-left" />
 </picture>
</a>
