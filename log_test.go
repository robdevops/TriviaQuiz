package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddonLogsToSignalbot(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(func(k string) string {
		if k == "QUIZ_STATE_DIR" {
			return dir
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := newServer(cfg, realClock{}, rand.New(rand.NewPCG(1, 2)), nil)
	if err != nil {
		t.Fatal(err)
	}
	s.log.Printf("test diagnostic %d", 1)
	var wire bytes.Buffer
	if err := s.srv.Run(context.Background(), strings.NewReader(""), &wire); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(wire.String(), `"method":"notifications/message"`) ||
		!strings.Contains(wire.String(), `"data":"test diagnostic 1"`) {
		t.Fatalf("no diagnostic in bot log: %s", wire.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "quiz.log")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected local log: %v", err)
	}
	protocolLog(&wire, "error", "can't start")
	if !strings.Contains(wire.String(), `"level":"error"`) ||
		!strings.Contains(wire.String(), `"data":"can't start"`) {
		t.Fatalf("no lifecycle diagnostic in bot log: %s", wire.String())
	}
}
