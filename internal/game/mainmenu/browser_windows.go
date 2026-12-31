// SPDX-License-Identifier: GPL-3.0-only

package mainmenu

import "golang.org/x/sys/windows"

func openDraft(address string) error {
	url, err := windows.UTF16PtrFromString(address)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, url, nil, nil, windows.SW_SHOWNORMAL)
}
