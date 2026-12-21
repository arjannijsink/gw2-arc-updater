// gw2-arc-updater keeps ArcDPS up to date (or switches it off) and then
// starts Guild Wars 2.
package main

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	"os"
	"path/filepath"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"

	"github.com/arjannijsink/gw2-arc-updater/assets"
	"github.com/arjannijsink/gw2-arc-updater/internal/arcdps"
	"github.com/arjannijsink/gw2-arc-updater/internal/config"
	"github.com/arjannijsink/gw2-arc-updater/internal/gw2"
)

type app struct {
	cfg config.Config

	win       *walk.MainWindow
	status    *walk.Label
	pathLbl   *walk.Label
	arcCheck  *walk.CheckBox
	progress  *walk.ProgressBar
	playBtn   *walk.PushButton
	changeBtn *walk.PushButton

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
	for _, a := range os.Args[1:] {
		switch a {
		case "-noarc", "--noarc":
			cfg.LoadArcDPS = false
		case "-arc", "--arc":
			cfg.LoadArcDPS = true
		}
	}
	a := &app{cfg: cfg}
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
								Checked:          a.cfg.LoadArcDPS,
								MaxSize:          Size{Width: 18},
								OnCheckedChanged: func() { a.cfg.LoadArcDPS = a.arcCheck.Checked() },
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
							HSpacer{},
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
		a.choosePath()
		return
	}
	a.setPath(a.cfg.GamePath)
	a.status.SetText("Ready.")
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
	for _, w := range []walk.Widget{a.playBtn, a.changeBtn, a.arcCheck} {
		w.SetEnabled(false)
	}
	a.progress.SetVisible(true)

	exe, args, loadArc := a.cfg.GamePath, a.cfg.LaunchArgs, a.cfg.LoadArcDPS
	arc := arcdps.New(filepath.Dir(exe))

	go func() {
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
		time.Sleep(800 * time.Millisecond)
		a.win.Synchronize(func() { a.win.Close() })
	}()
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
		for _, w := range []walk.Widget{a.playBtn, a.changeBtn, a.arcCheck} {
			w.SetEnabled(true)
		}
		a.status.SetText("Ready.")
	})
}

func (a *app) save() {
	if err := a.cfg.Save(); err != nil {
		a.status.SetText("Could not save settings: " + err.Error())
	}
}
