// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package mainmenu

import (
	"os/exec"
	"runtime"
)

func openDraft(address string) error {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}

	cmd := exec.Command(command, address)

	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()

	return nil
}
