package config

// Run is the saved config plus this run's ArcDPS choice. -arc and -noarc
// on the command line set LoadArc for this run only; Config keeps the saved
// value, so saving for any other reason doesn't store the flag.
type Run struct {
	Config  Config // what is saved
	LoadArc bool   // whether this run loads ArcDPS
}

// NewRun applies -arc/-noarc (the last one wins) on top of c.
func NewRun(c Config, args []string) Run {
	r := Run{Config: c, LoadArc: c.LoadArcDPS}
	for _, a := range args {
		switch a {
		case "-noarc", "--noarc":
			r.LoadArc = false
		case "-arc", "--arc":
			r.LoadArc = true
		}
	}
	return r
}

// SetLoadArc records a change made by hand: it applies now and is saved.
func (r *Run) SetLoadArc(on bool) {
	r.LoadArc = on
	r.Config.LoadArcDPS = on
}
