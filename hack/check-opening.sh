#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
set -euo pipefail

export TEST_GAMEDATA_PATH="$PWD/gamedata"
if [[ ! -r $TEST_GAMEDATA_PATH/div.exe ]]; then
    echo 'Opening checks require a readable gamedata/div.exe at the project root.' >&2
    exit 1
fi

# Go exits successfully for skipped tests and an empty match.
scenarios='BasementChest|BasementExit|Journal|HerbDelivery|AbandonedHouseLadder'
go test -buildvcs=false -tags=playtest,gamedata -count=1 -v -run "^TestPlay($scenarios)$" ./internal/game | awk -v names="$scenarios" '
    BEGIN { split(names, tests, /[|]/) }
    /^--- PASS:/ { passed[$3] = 1 }
    /--- SKIP:/ { skipped = 1 }
    { print }
    END {
        for (i in tests) {
            name = "TestPlay" tests[i]
            if (!(name in passed)) {
                print "Missing passing scenario:", name > "/dev/stderr"
                failed = 1
            }
        }
        if (failed || skipped) exit 1
    }
'
