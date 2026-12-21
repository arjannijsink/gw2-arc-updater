# gw2-updater

A small Windows launcher for Guild Wars 2. It shows a splash screen, keeps
[ArcDPS](https://www.deltaconnected.com/arcdps/) up to date, and then starts
the game.

## What it does

1. Finds `Gw2-64.exe` (registry, Steam and the usual install folders). If it
   can't, it asks you to pick the exe; you can change it any time with
   **Change…**.
2. Counts down a few seconds on the splash screen. Touch anything to stop the
   countdown.
3. If **Load ArcDPS** is ticked, it compares `d3d11.dll` in the game folder
   with the published `d3d11.dll.md5sum` and downloads the new build only when
   it differs. The old dll is kept as `d3d11.dll.bak`.
4. If **Load ArcDPS** is unticked (for example right after a game patch, when
   ArcDPS can crash the game), it renames `d3d11.dll` to `d3d11.dll.disabled`
   so the game starts clean. Ticking it again puts it back and updates it.
5. Starts the game and closes.

You can also start it with `-noarc` or `-arc` to override the checkbox, e.g.
from a second shortcut.

## Settings

Stored in `%APPDATA%\gw2-updater\config.json`:

```json
{
  "gamePath": "C:\\Program Files\\Guild Wars 2\\Gw2-64.exe",
  "loadArcDPS": true,
  "launchArgs": ["-autologin"],
  "autoLaunchSeconds": 5
}
```

Set `autoLaunchSeconds` to `0` to always wait for **Play**.

## Building

Needs Go 1.26+. Works from macOS or Linux too (no cgo):

```sh
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o dist/gw2-updater.exe .
```

`rsrc_windows_amd64.syso` embeds `gw2-updater.manifest` (needed for the
Windows common controls). Regenerate it after editing the manifest:

```sh
go run github.com/akavel/rsrc@latest -manifest gw2-updater.manifest -arch amd64 -o rsrc_windows_amd64.syso
```

GitHub Actions builds the exe on every push, and attaches it to a release when
you push a `v*` tag.
