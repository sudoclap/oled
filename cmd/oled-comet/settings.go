package main

import "fmt"

type preferences struct {
	Timeout           string `json:"idle_timeout"`
	Animation         string `json:"animation"`
	RespectFullscreen bool   `json:"respect_fullscreen"`
	Hotkey            string `json:"hotkey,omitempty"`
}

func defaults() preferences {
	return preferences{Timeout: "adaptive", Animation: "comets", RespectFullscreen: true}
}

var timeouts = [...]struct {
	key, label string
	minutes    uint64
}{
	{"adaptive", "Automatic (2–5 min)", 0},
	{"1", "1 minute", 1},
	{"2", "2 minutes", 2},
	{"5", "5 minutes", 5},
	{"10", "10 minutes", 10},
	{"15", "15 minutes", 15},
	{"manual", "Manual only", 0},
}

func (p preferences) validate() error {
	if p.Animation != "comets" && p.Animation != "blackout" {
		return fmt.Errorf("invalid animation")
	}
	if p.Hotkey != "" {
		if _, ok := parseShortcut(p.Hotkey); !ok {
			return fmt.Errorf("invalid keyboard shortcut")
		}
	}
	for _, option := range timeouts {
		if p.Timeout == option.key {
			return nil
		}
	}
	return fmt.Errorf("invalid idle timeout")
}

func (p preferences) description() string {
	if p.Timeout == "adaptive" {
		return idleDescription()
	}
	for _, option := range timeouts {
		if option.key == p.Timeout {
			return option.label
		}
	}
	return "Manual only"
}

func (p preferences) due(idle, recent uint64) bool {
	if p.Timeout == "adaptive" {
		return idle >= quietIdleMs || (idle >= workIdleMs && recent <= recentInputMs)
	}
	for _, option := range timeouts {
		if option.key == p.Timeout {
			return option.minutes > 0 && idle >= option.minutes*60_000
		}
	}
	return false
}
