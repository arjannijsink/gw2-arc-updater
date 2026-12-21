# gw2-arc-updater

A launcher for Guild Wars 2 on Windows that keeps
[ArcDPS](https://www.deltaconnected.com/arcdps/) up to date. Start the game
through it instead of the normal shortcut: it downloads the latest ArcDPS if
there is a new build, and then starts Guild Wars 2.

Right after a game patch, ArcDPS can crash the game until its author releases
a fix. For those days you can untick **Load ArcDPS** and the game starts
without it. Tick it again once a fixed build is out.

## Running it on Windows

1. Download `gw2-updater.exe`:
   - from the [Releases](../../releases) page, or
   - from the latest successful run under [Actions](../../actions) (open the
     run, then download the `gw2-updater` artifact and unzip it).
2. Put `gw2-updater.exe` anywhere you like, for example in
   `C:\Users\<you>\Games\`.
3. Double-click it. Windows SmartScreen may warn about an unknown publisher
   because the exe isn't signed: click **More info**, then **Run anyway**.
4. The first time, it looks for Guild Wars 2 by itself. If it can't find it,
   pick `Gw2-64.exe` in your game folder. Use **Change…** to point it at a
   different install later.
5. Tick or untick **Load ArcDPS**, then click **Play**.

To use it every day, right-click `gw2-updater.exe`, choose **Send to >
Desktop (create shortcut)**, and start the game from that shortcut.

If you want a shortcut that always starts without ArcDPS, make a second
shortcut and add ` -noarc` after the path in **Target**, for example:

```
"C:\Users\<you>\Games\gw2-updater.exe" -noarc
```

If ArcDPS can't be updated with an "access denied" error, the game folder
isn't writable for your user. Right-click the exe and choose **Run as
administrator**, or give your user write access to the Guild Wars 2 folder.

## How ArcDPS is handled

- ArcDPS lives in the game folder as `d3d11.dll`. The launcher compares it
  with the checksum published on deltaconnected.com and only downloads when
  they differ. The previous version is kept as `d3d11.dll.bak`.
- With **Load ArcDPS** unticked, `d3d11.dll` is renamed to
  `d3d11.dll.disabled`, so the game doesn't load it. Ticking it again renames
  it back and updates it.

## Settings

Your choices are saved in `%APPDATA%\gw2-updater\config.json`. You can edit
the file to add launch arguments for the game:

```json
{
  "gamePath": "C:\\Program Files\\Guild Wars 2\\Gw2-64.exe",
  "loadArcDPS": true,
  "launchArgs": ["-autologin"]
}
```

## Building from source

Needs Go 1.26+. It cross-compiles from macOS or Linux too:

```sh
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o dist/gw2-updater.exe .
```

`rsrc_windows_amd64.syso` embeds `gw2-updater.manifest` and the exe icon
(`assets/icon.ico`). Regenerate it after changing either:

```sh
go run github.com/akavel/rsrc@v0.10.2 -manifest gw2-updater.manifest -ico assets/icon.ico -arch amd64 -o rsrc_windows_amd64.syso
```

The artwork in `assets/` is original and was generated with
`tools/make_art.py` (Python + Pillow).

GitHub Actions builds the exe on every push to main. Push a tag such as
`v0.1.0` to publish it on the Releases page.
