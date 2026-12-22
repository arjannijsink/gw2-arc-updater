<div align="center">

<img src="assets/splash.jpg" alt="GW2 Arc Updater" width="720">

# GW2 Arc Updater

**Keep ArcDPS up to date and start Guild Wars 2 with one click.**

[![Build](https://github.com/arjannijsink/gw2-arc-updater/actions/workflows/build.yml/badge.svg)](https://github.com/arjannijsink/gw2-arc-updater/actions/workflows/build.yml)
![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6?logo=windows&logoColor=white)
![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)

### [⬇️ Download the latest release](https://github.com/arjannijsink/gw2-arc-updater/releases/latest)

</div>

---

## Why

[ArcDPS](https://www.deltaconnected.com/arcdps/) gets new builds regularly, and
updating it by hand gets old fast. Start the game through this launcher
instead of the normal shortcut: it fetches the latest ArcDPS when there is a
new build, and then starts Guild Wars 2.

Right after a game patch, ArcDPS can crash the game until its author releases
a fix. The launcher notices when that happens and offers to start the game
without ArcDPS, just that once.

## Features

- 🔄 **Automatic ArcDPS updates**: only downloads when the published checksum
  changes, and keeps the previous version as a backup.
- ⚠️ **Patch warning**: tells you when Guild Wars 2 has been patched but
  ArcDPS hasn't been updated since, and offers to start without it.
- 🛑 **One-click ArcDPS toggle**: start the game without ArcDPS whenever you
  like, without deleting anything.
- ⬆️ **Updates itself**: when a new launcher release is out, an **Update**
  button appears in the window.
- 🔍 **Finds your game**: detects Guild Wars 2 by itself (standalone or Steam),
  or lets you pick `Gw2-64.exe`.
- ⚙️ **Launch arguments**: pass your usual arguments, such as `-autologin`, to
  the game.
- 📦 **One small exe**: nothing to install.

## Getting started

1. Download `gw2-updater.exe` from the
   [latest release](https://github.com/arjannijsink/gw2-arc-updater/releases/latest).
2. Put it anywhere you like, for example in `C:\Users\<you>\Games\`.
3. Double-click it. Windows SmartScreen may warn about an unknown publisher
   because the exe isn't signed: click **More info**, then **Run anyway**.
4. The first time, it looks for Guild Wars 2 by itself. If it can't find it,
   pick `Gw2-64.exe` in your game folder. Use **Change…** to point it at a
   different install later.
5. Tick or untick **Load ArcDPS**, then click **Play**.

> [!TIP]
> To use it every day, right-click `gw2-updater.exe`, choose
> **Send to > Desktop (create shortcut)**, and start the game from that
> shortcut.

**A shortcut that always skips ArcDPS:** make a second shortcut and add
` -noarc` after the path in **Target**. It only affects starts from that
shortcut; your normal shortcut keeps your **Load ArcDPS** setting.

```
"C:\Users\<you>\Games\gw2-updater.exe" -noarc
```

> [!NOTE]
> If updating ArcDPS fails with an "access denied" error, your user can't
> write to the game folder. Right-click the exe and choose
> **Run as administrator**, or give your user write access to the Guild Wars 2
> folder.

## How ArcDPS is handled

| Load ArcDPS | What the launcher does |
| --- | --- |
| ✅ Ticked | Compares `d3d11.dll` in the game folder with the checksum on deltaconnected.com and downloads the new build only when they differ. The previous version is kept as `d3d11.dll.bak`. |
| ⚠️ Game patched, ArcDPS not | Before starting, the launcher asks ArenaNet's servers for the current game build (the game patches itself only after it starts, so the local files are still old). If the build is newer than at your last start with ArcDPS, and ArcDPS hasn't changed since or was last published on an earlier day than the newest game update listed on the [Guild Wars 2 wiki](https://wiki.guildwars2.com/wiki/Game_updates), it asks whether to start without ArcDPS this time. Your **Load ArcDPS** setting stays as it is, so the next start checks again, and a new ArcDPS build is installed as usual once it's out. |
| ⬜ Unticked | Renames `d3d11.dll` to `d3d11.dll.disabled`, so the game doesn't load it. Ticking it again renames it back and updates it. |

## Updating the launcher

The window shows the launcher's version in the bottom-left corner. When a newer
release is published on GitHub, an **Update to vX.Y.Z** button appears next to
**Quit**. Clicking it downloads the new `gw2-updater.exe`, checks it against the
release's SHA-256 checksum, puts it in place of the running exe (under the same
file name) and restarts. Nothing is downloaded until you click. If the exe's
folder isn't writable, download the new release from GitHub yourself.

## Settings

Your choices are saved in `%APPDATA%\gw2-updater\config.json`, together with
the game build, ArcDPS checksum and time of your last start with ArcDPS (for the
patch warning). Edit the file to add launch arguments for the game:

```json
{
  "gamePath": "C:\\Program Files\\Guild Wars 2\\Gw2-64.exe",
  "loadArcDPS": true,
  "launchArgs": ["-autologin"]
}
```

<details>
<summary><strong>🛠️ Building from source</strong></summary>

<br>

Needs Go 1.26 or later. It also cross-compiles from macOS or Linux:

```sh
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o dist/gw2-updater.exe .
```

`rsrc_windows_amd64.syso` embeds `gw2-updater.manifest` and the exe icon
(`assets/icon.ico`). Regenerate it after changing either:

```sh
go run github.com/akavel/rsrc@v0.10.2 -manifest gw2-updater.manifest -ico assets/icon.ico -arch amd64 -o rsrc_windows_amd64.syso
```

The artwork in `assets/` is original.

GitHub Actions builds the exe on every push to `main`. Push a tag such as
`v0.3.0` to publish it on the Releases page.

</details>

---

<div align="center">
<sub>A fan-made, unofficial tool. Not affiliated with or endorsed by ArenaNet, NCSOFT or deltaconnected.<br><br>
© ArenaNet LLC. All rights reserved. NCSOFT, ArenaNet, Guild Wars, Guild Wars 2, GW2, Heart of Thorns, Path of Fire, End of Dragons, Secrets of the Obscure, Janthir Wilds, Visions of Eternity, and all associated logos, designs, and composite marks are trademarks or registered trademarks of NCSOFT Corporation. All other trademarks are the property of their respective owners.</sub>
</div>
