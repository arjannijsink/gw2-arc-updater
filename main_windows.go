// gw2-arc-updater keeps ArcDPS up to date (or switches it off) and then
// starts Guild Wars 2.
package main

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"

	"github.com/arjannijsink/gw2-arc-updater/assets"
	"github.com/arjannijsink/gw2-arc-updater/internal/arcdps"
	"github.com/arjannijsink/gw2-arc-updater/internal/config"
	"github.com/arjannijsink/gw2-arc-updater/internal/gw2"
	"github.com/arjannijsink/gw2-arc-updater/internal/patchcheck"
	"github.com/arjannijsink/gw2-arc-updater/internal/selfupdate"
)

// version is set at build time: -ldflags "-X main.version=v0.4.0".
var version = "dev"

type app struct {
	cfg  *config.Config // saved settings (sess.Config)
	sess *config.Run

	win       *walk.MainWindow
	status    *walk.Label
	pathLbl   *walk.Label
	arcCheck  *walk.CheckBox
	progress  *walk.ProgressBar
	playBtn   *walk.PushButton
	changeBtn *walk.PushButton
	updateBtn *walk.PushButton

	exe     string             // path of this launcher's exe
	release selfupdate.Release // newer release, once found

	busy bool
}

var (
	bgColor    = walk.RGB(14, 16, 22)
	textColor  = walk.RGB(222, 224, 230)
	mutedColor = walk.RGB(140, 146, 160)
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		walk.MsgBox(nil, "GW2 Arc Updater", "Could not read settings, using defaults:\n"+err.Error(), walk.MsgBoxIconWarning)
		cfg = config.Default()
	}
	// -arc/-noarc apply to this run only and are never saved.
	r := config.NewRun(cfg, os.Args[1:])
	a := &app{cfg: &r.Config, sess: &r}
	if p, err := os.Executable(); err == nil {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		a.exe = p
		go cleanupOld(p)
	}
	if err := a.run(); err != nil {
		walk.MsgBox(nil, "GW2 Arc Updater", err.Error(), walk.MsgBoxIconError)
	}
}

func decode(b []byte) image.Image {
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	return im
}

func (a *app) run() error {
	body := Font{Family: "Segoe UI", PointSize: 10}
	dark := SolidColorBrush{Color: bgColor}

	splash, err := walk.NewBitmapFromImageForDPI(decode(assets.Splash), 96)
	if err != nil {
		return err
	}

	err = MainWindow{
		AssignTo:   &a.win,
		Title:      "GW2 Arc Updater",
		Size:       Size{Width: 660, Height: 520},
		MinSize:    Size{Width: 660, Height: 520},
		MaxSize:    Size{Width: 660, Height: 520},
		Font:       body,
		Background: dark,
		Layout:     VBox{MarginsZero: true, SpacingZero: true},
		Children: []Widget{
			ImageView{
				Image:   splash,
				Mode:    ImageViewModeZoom,
				MinSize: Size{Width: 640, Height: 320},
				MaxSize: Size{Width: 640, Height: 320},
			},
			Composite{
				Background: dark,
				Layout:     VBox{Margins: Margins{Left: 22, Top: 10, Right: 22, Bottom: 16}, Spacing: 8},
				Children: []Widget{
					Label{AssignTo: &a.status, Text: "Getting ready…", TextColor: textColor},
					ProgressBar{AssignTo: &a.progress, MarqueeMode: true, MaxSize: Size{Height: 6}, Visible: false},
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 4},
						Children: []Widget{
							CheckBox{
								AssignTo:         &a.arcCheck,
								Checked:          a.sess.LoadArc,
								MaxSize:          Size{Width: 18},
								OnCheckedChanged: a.arcChanged,
							},
							Label{
								Text:        "Load ArcDPS (untick after a game patch if it crashes)",
								TextColor:   textColor,
								OnMouseDown: func(x, y int, b walk.MouseButton) { a.toggleArc() },
							},
							HSpacer{},
						},
					},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							Label{AssignTo: &a.pathLbl, EllipsisMode: EllipsisPath, TextColor: mutedColor},
							PushButton{AssignTo: &a.changeBtn, Text: "Change…", MaxSize: Size{Width: 90}, OnClicked: a.choosePath},
						},
					},
					VSpacer{},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							Label{Text: version, TextColor: mutedColor},
							HSpacer{},
							PushButton{AssignTo: &a.updateBtn, Visible: false, MinSize: Size{Width: 120}, OnClicked: a.selfUpdate},
							PushButton{Text: "Quit", MinSize: Size{Width: 90}, OnClicked: func() { a.win.Close() }},
							PushButton{AssignTo: &a.playBtn, Text: "Play", MinSize: Size{Width: 120}, OnClicked: a.play},
						},
					},
				},
			},
		},
	}.Create()
	if err != nil {
		return err
	}

	// Icon group 2 in rsrc_windows_amd64.syso (1 is the manifest).
	if ic, err := walk.NewIconFromResourceId(2); err == nil {
		a.win.SetIcon(ic)
	}
	// Fixed-size window: drop the maximize box and resizable border.
	style := win.GetWindowLong(a.win.Handle(), win.GWL_STYLE)
	win.SetWindowLong(a.win.Handle(), win.GWL_STYLE, style&^(win.WS_MAXIMIZEBOX|win.WS_THICKFRAME))

	a.win.Synchronize(a.start)
	a.win.Run()
	return nil
}

// arcChanged saves a change of the checkbox made by hand. Setting the
// initial value (from a -arc/-noarc flag) leaves the saved value alone.
func (a *app) arcChanged() {
	if a.arcCheck == nil || a.arcCheck.Checked() == a.sess.LoadArc {
		return
	}
	a.sess.SetLoadArc(a.arcCheck.Checked())
}

func (a *app) toggleArc() {
	if a.busy {
		return
	}
	a.arcCheck.SetChecked(!a.arcCheck.Checked())
}

// start resolves the game path. Nothing launches until Play is clicked.
func (a *app) start() {
	if !gw2.Valid(a.cfg.GamePath) {
		if p, err := gw2.Detect(); err == nil {
			a.cfg.GamePath = p
			a.save()
		}
	}
	if !gw2.Valid(a.cfg.GamePath) {
		a.setPath("")
		a.status.SetText("Guild Wars 2 was not found. Pick Gw2-64.exe to continue.")
		a.checkForUpdate()
		a.choosePath()
		return
	}
	a.setPath(a.cfg.GamePath)
	a.status.SetText("Ready.")
	a.checkForUpdate()
}

// cleanupOld removes the exe.old left by a previous self-update. The old
// process may still be closing, so it retries for a few seconds.
func cleanupOld(exe string) {
	for i := 0; i < 10; i++ {
		if selfupdate.Cleanup(exe) == nil {
			return
		}
		time.Sleep(time.Second)
	}
}

// checkForUpdate looks for a newer release in the background. Any failure
// means "no update" and shows nothing.
func (a *app) checkForUpdate() {
	if a.exe == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		c := selfupdate.Client{HTTP: &http.Client{Timeout: 10 * time.Second}}
		rel, err := c.Latest(ctx)
		if err != nil || !selfupdate.Newer(version, rel.Version) {
			return
		}
		a.win.Synchronize(func() {
			a.release = rel
			a.updateBtn.SetText("Update to " + rel.Version)
			a.updateBtn.SetVisible(true)
			a.updateBtn.SetEnabled(!a.busy)
		})
	}()
}

// selfUpdate downloads the newer release, swaps it in, starts it and quits.
func (a *app) selfUpdate() {
	if a.busy || a.release.Version == "" {
		return
	}
	a.busy = true
	a.setControls(false)
	a.progress.SetVisible(true)
	a.status.SetText("Downloading " + a.release.Version + "…")
	rel, exe := a.release, a.exe

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		err := selfupdate.Client{HTTP: &http.Client{}}.Install(ctx, rel, exe)
		cancel()
		if err != nil {
			a.win.Synchronize(func() {
				walk.MsgBox(a.win, "GW2 Arc Updater", "The update could not be installed:\n"+err.Error(), walk.MsgBoxIconError)
			})
			a.reset()
			return
		}
		// Same arguments as this run, so a -noarc shortcut keeps working.
		if err := exec.Command(exe, os.Args[1:]...).Start(); err != nil {
			a.win.Synchronize(func() {
				walk.MsgBox(a.win, "GW2 Arc Updater", rel.Version+" is installed, but could not be started:\n"+err.Error()+"\n\nStart the launcher again yourself.", walk.MsgBoxIconWarning)
				a.win.Close()
			})
			return
		}
		a.win.Synchronize(func() { a.win.Close() })
	}()
}

func (a *app) setPath(p string) {
	if p == "" {
		a.pathLbl.SetText("No game selected")
		a.playBtn.SetEnabled(false)
		return
	}
	a.pathLbl.SetText(p)
	a.pathLbl.SetToolTipText(p)
	a.playBtn.SetEnabled(true)
}

func (a *app) choosePath() {
	dlg := walk.FileDialog{
		Title:  "Select Gw2-64.exe",
		Filter: "Guild Wars 2 (Gw2-64.exe)|Gw2-64.exe|Programs (*.exe)|*.exe",
	}
	if a.cfg.GamePath != "" {
		dlg.InitialDirPath = filepath.Dir(a.cfg.GamePath)
	}
	ok, err := dlg.ShowOpen(a.win)
	if err != nil || !ok {
		return
	}
	if !gw2.Valid(dlg.FilePath) {
		walk.MsgBox(a.win, "GW2 Arc Updater", "Please select Gw2-64.exe.", walk.MsgBoxIconWarning)
		return
	}
	a.cfg.GamePath = dlg.FilePath
	a.save()
	a.setPath(a.cfg.GamePath)
	a.status.SetText("Ready.")
}

func (a *app) play() {
	if a.busy || !gw2.Valid(a.cfg.GamePath) {
		return
	}
	a.busy = true
	a.save()
	a.setControls(false)
	a.progress.SetVisible(true)

	exe, args, loadArc := a.cfg.GamePath, a.cfg.LaunchArgs, a.sess.LoadArc
	saved := patchcheck.State{Build: a.cfg.LastGameBuild, ArcMD5: a.cfg.LastArcMD5, LastStart: a.cfg.LastArcStart}
	arc := arcdps.New(filepath.Dir(exe))

	go func() {
		// Is the game newer than at the last start with ArcDPS, while
		// ArcDPS itself is not? Then it may crash the patched game.
		var live int
		var arcMD5 string
		arcOK := false
		if loadArc {
			a.setStatus("Checking for a game patch…")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			src := patchcheck.Source{Client: &http.Client{Timeout: 5 * time.Second}, API: patchcheck.APIURL, CDN: patchcheck.CDNURL}
			live, _ = src.LiveBuild(ctx)
			cancel()
			ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
			arcMD5, _ = arc.RemoteMD5(ctx)
			cancel()
			// ArcDPS changed since the last start, but maybe before the
			// patch: compare its date with the wiki's newest update day.
			var dates patchcheck.Dates
			if patchcheck.Patched(saved, live) && !patchcheck.SameArc(saved, live, arcMD5) {
				ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
				dates.ArcModified, _ = arc.RemoteModified(ctx)
				if !dates.ArcModified.IsZero() {
					dates.Update, _ = patchcheck.LatestUpdate(ctx, &http.Client{Timeout: 3 * time.Second}, patchcheck.WikiAPI, time.Now())
				}
				cancel()
			}
			if patchcheck.ShouldWarn(saved, live, arcMD5, dates) {
				switch a.askPatch() {
				case walk.DlgCmdYes: // this start only; the setting stays on
					loadArc = false
				case walk.DlgCmdNo:
				default:
					a.reset()
					return
				}
			}
		}

		if loadArc {
			a.setStatus("Checking for ArcDPS updates…")
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			res, err := arc.Update(ctx)
			cancel()
			if err != nil {
				msg := "ArcDPS could not be updated:\n" + err.Error() + "\n\nStart the game anyway?"
				if !a.ask(msg) {
					a.reset()
					return
				}
			} else {
				arcOK = true
				a.setStatus(res.String() + ".")
			}
		} else {
			a.setStatus("Starting without ArcDPS…")
			if err := arc.Disable(); err != nil {
				msg := "ArcDPS could not be switched off:\n" + err.Error() + "\n\nStart the game anyway?"
				if !a.ask(msg) {
					a.reset()
					return
				}
			}
		}

		a.setStatus("Starting Guild Wars 2…")
		if err := gw2.Launch(exe, args); err != nil {
			a.win.Synchronize(func() {
				walk.MsgBox(a.win, "GW2 Arc Updater", "Could not start the game:\n"+err.Error(), walk.MsgBoxIconError)
			})
			a.reset()
			return
		}
		a.win.Synchronize(func() {
			if loadArc && arcOK {
				next := patchcheck.Next(saved, live, arcMD5, time.Now())
				a.cfg.LastGameBuild, a.cfg.LastArcMD5, a.cfg.LastArcStart = next.Build, next.ArcMD5, next.LastStart
				_ = a.cfg.Save()
			}
		})
		time.Sleep(800 * time.Millisecond)
		a.win.Synchronize(func() { a.win.Close() })
	}()
}

// askPatch warns that the game was patched but ArcDPS was not. Yes starts
// without ArcDPS this once, No starts with it anyway, Cancel stops.
func (a *app) askPatch() int {
	msg := "Guild Wars 2 has been patched and ArcDPS hasn't been updated since, so it may crash the game.\n\n" +
		"Start without ArcDPS this time?\n\n" +
		"Yes: start without ArcDPS (just this once)\n" +
		"No: start with ArcDPS anyway\n" +
		"Cancel: don't start"
	answer := make(chan int, 1)
	a.win.Synchronize(func() {
		answer <- walk.MsgBox(a.win, "GW2 Arc Updater", msg, walk.MsgBoxYesNoCancel|walk.MsgBoxIconWarning)
	})
	return <-answer
}

func (a *app) setControls(on bool) {
	for _, w := range []walk.Widget{a.playBtn, a.changeBtn, a.arcCheck, a.updateBtn} {
		w.SetEnabled(on)
	}
}

func (a *app) setStatus(s string) { a.win.Synchronize(func() { a.status.SetText(s) }) }

// ask shows a Yes/No box on the UI thread and waits for the answer.
func (a *app) ask(msg string) bool {
	answer := make(chan bool, 1)
	a.win.Synchronize(func() {
		answer <- walk.MsgBox(a.win, "GW2 Arc Updater", msg, walk.MsgBoxYesNo|walk.MsgBoxIconWarning) == walk.DlgCmdYes
	})
	return <-answer
}

func (a *app) reset() {
	a.win.Synchronize(func() {
		a.busy = false
		a.progress.SetVisible(false)
		a.setControls(true)
		a.playBtn.SetEnabled(gw2.Valid(a.cfg.GamePath))
		a.status.SetText("Ready.")
	})
}

func (a *app) save() {
	if err := a.cfg.Save(); err != nil {
		a.status.SetText("Could not save settings: " + err.Error())
	}
}
