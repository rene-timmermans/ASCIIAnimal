package app

import (
	"os"
	"testing"
)

// A settings test once wrote its pet named Test into the user's real save.
// Isolate the entire test binary, including helpers that do not set their own XDG.
var testConfigRoot string

func TestMain(m *testing.M) {
	root, err := os.MkdirTemp("", "asciianimal-unit-")
	if err != nil {
		panic(err)
	}
	testConfigRoot = root
	if err := os.Setenv("XDG_CONFIG_HOME", root); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(root)
	os.Exit(code)
}
