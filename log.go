package main

import (
	"strings"

	"github.com/robdevops/signalbot/addon"
)

// addonLogWriter forwards the addon's operational logs to signalbot.
type addonLogWriter struct{ srv *addon.Server }

func (w addonLogWriter) Write(p []byte) (int, error) {
	w.srv.Log("info", strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}
