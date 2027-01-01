package main

import "testing"

func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	cfg, err := loadAppConfig()
	if err != nil || cfg.preferences != defaults() {
		t.Fatal(cfg, err)
	}
	cfg.MonitorIdentity = "PATH:panel"
	cfg.preferences = preferences{"manual", "blackout", false, "Ctrl+Shift+PageUp"}
	for _, id := range []string{"PATH:panel", "PATH:other"} {
		cfg.MonitorIdentity = id
		if err := saveAppConfig(cfg); err != nil {
			t.Fatal(err)
		}
		got, err := loadAppConfig()
		if err != nil || got != cfg {
			t.Fatal(got, err)
		}
	}
	for _, bad := range []preferences{{"3", "comets", true, ""}, {"1", "unknown", true, ""}, {"manual", "blackout", true, "Space"}} {
		invalid := cfg
		invalid.preferences = bad
		if saveAppConfig(invalid) == nil {
			t.Fatal("saved", invalid)
		}
	}
	if got, err := loadAppConfig(); err != nil || got != cfg {
		t.Fatal(got, err)
	}
}

func TestTimeoutOptions(t *testing.T) {
	p := defaults()
	p.RespectFullscreen = false
	for _, o := range timeouts {
		p.Timeout = o.key
		if p.validate() != nil || p.description() == "" {
			t.Fatal(o)
		}
		var i idleTracker
		check := func() bool { t.Fatal("unexpected fullscreen probe"); return true }
		if o.key == "manual" {
			if (controls{}).automatic(p) || i.shouldStart(86400000, p, check) {
				t.Fatal("manual timer")
			}
			continue
		}
		deadline := o.minutes * 60000
		if o.key == "adaptive" {
			deadline = quietIdleMs
		}
		if i.shouldStart(deadline-1, p, check) || !i.shouldStart(deadline, p, check) {
			t.Fatal(o)
		}
	}
}

func TestPauseDeadline(t *testing.T) {
	c := controls{manualPause: true, pauseUntil: 900000}
	if c.expire(899999) || !c.expire(900000) || c.expire(900001) || c.manualPause || c.pauseUntil != 0 {
		t.Fatal(c)
	}
	c.manualPause = true
	if c.expire(86400000) || !c.manualPause {
		t.Fatal(c)
	}
}

func TestShortcutChoices(t *testing.T) {
	for _, label := range []string{"Ctrl+Shift+O", "Ctrl+Alt+PageDown", "Alt+Shift+F11", "Ctrl+Alt+Shift+9", "Ctrl+Shift+Home", "Ctrl+Alt+End"} {
		s, ok := parseShortcut(label)
		if !ok || s.label() != label {
			t.Fatal(label)
		}
	}
	for _, label := range []string{"", "Esc", "Ctrl+O", "Ctrl+Shift+Space", "Ctrl+Alt+F4", "Ctrl+Shift+F12", "Ctrl+Shift+Z ", "Ctrl+Ctrl+Shift+A", "Ctrl+Alt+F01", "Ctrl+Shift+F0"} {
		if _, ok := parseShortcut(label); ok {
			t.Fatal(label)
		}
	}
	s, _ := parseShortcut("Ctrl+Shift+O")
	var m modifierState
	m.update(0xa3, true)
	m.update(0xa0, true)
	if !s.matches('O', m) || s.matches('P', m) {
		t.Fatal("wrong shortcut")
	}
	m.update(0xa4, true)
	if s.matches('O', m) {
		t.Fatal("unexpected Alt")
	}
}

func TestBannerPlacement(t *testing.T) {
	for _, r := range []rect{{-1080, -480, 0, 1440}, {0, 0, 3440, 1440}, {-500, 0, -180, 240}} {
		for _, dpi := range []int32{96, 120, 144, 192, 384} {
			for _, center := range []bool{false, true} {
				b := bannerBounds(r, 490, 112, dpi, center)
				if b.Left < r.Left || b.Top < r.Top || b.Right > r.Right || b.Bottom > r.Bottom || b.Right <= b.Left || b.Bottom <= b.Top {
					t.Fatal(r, b)
				}
			}
		}
	}
}

func TestAutomaticLabelKeepsSavedKey(t *testing.T) {
	p := defaults()
	if p.Timeout != "adaptive" || timeouts[0].key != p.Timeout || timeouts[0].label != "Automatic (2–5 min)" {
		t.Fatal("automatic option changed")
	}
}
