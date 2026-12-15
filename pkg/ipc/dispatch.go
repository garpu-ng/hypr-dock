package ipc

import (
	"fmt"
	"strings"
	"sync/atomic"
)

// Newer Hyprland with a Lua config parses `dispatch` arguments as Lua
// (shorthand for hl.dispatch(...)); older versions and hyprlang configs use
// the legacy "dispatcher args" form. We try the Lua form first and fall back
// to the legacy one, remembering whichever worked.
var useLegacyDispatch atomic.Bool

func dispatch(luaExpr, legacy string) error {
	if !useLegacyDispatch.Load() {
		resp, err := Hyprctl("dispatch " + luaExpr)
		if err != nil {
			return err
		}
		if isOk(resp) {
			return nil
		}
	}

	resp, err := Hyprctl("dispatch " + legacy)
	if err != nil {
		return err
	}
	if isOk(resp) {
		useLegacyDispatch.Store(true)
		return nil
	}
	return fmt.Errorf("dispatch failed: %s", strings.TrimSpace(string(resp)))
}

func isOk(resp []byte) bool {
	return strings.TrimSpace(string(resp)) == "ok"
}

func FocusWindow(address string) error {
	return dispatch(
		fmt.Sprintf(`hl.dsp.focus({ window = "address:%s" })`, address),
		"focuswindow address:"+address,
	)
}

func CloseWindow(address string) error {
	return dispatch(
		fmt.Sprintf(`hl.dsp.window.close({ window = "address:%s" })`, address),
		"closewindow address:"+address,
	)
}
