// SPDX-License-Identifier: GPL-3.0-only

package gamedata

import (
	"fmt"
	"net/url"
	"os"
	"runtime"
	"runtime/debug"
)

const IssuesURL = "https://github.com/vvoland/opendivine/issues"

type NotFound struct {
	Explicit bool
	Checked  int
	Reason   string
}

func (e *NotFound) Error() string {
	return "could not find Divine Divinity. " + e.Reason +
		"\nInstall the game or use -gamedata with the folder containing div.exe." +
		"\nIf it is already installed, report this at " + IssuesURL +
		". Include your OS, OpenDivine version, store and install location. Remove personal details first."
}

func (e *NotFound) IssueURL() string {
	version := "unknown (please add the release you downloaded)"

	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			version = info.Main.Version
		}

		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				version = setting.Value
			}
		}
	}

	mode := "automatic"
	if e.Explicit {
		mode = "-gamedata"
	} else if os.Getenv("OPENDIVINE_GAMEDATA") != "" {
		mode = "automatic with OPENDIVINE_GAMEDATA set"
	}

	body := fmt.Sprintf(`OpenDivine could not find my Divine Divinity installation.

- System: %s/%s
- OpenDivine: %s
- Search: %s, folders checked: %d
- Result: %s

Please fill in the details below before submitting. Replace your username and other private details with placeholders.

- OS version:
- Store (Steam, GOG or other):
- Game folder containing div.exe:
- How I launched OpenDivine and what I tried:`, runtime.GOOS, runtime.GOARCH, version, mode, e.Checked, e.Reason)

	return IssuesURL + "/new?" + url.Values{"title": {"OpenDivine cannot find Divine Divinity"}, "body": {body}}.Encode()
}
