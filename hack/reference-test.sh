#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Exercise actual Wine input and capture, not the original game.
set -euo pipefail

fixture=$(mktemp -d)
trap 'rm -rf -- "$fixture"' EXIT
i686-w64-mingw32-gcc -mwindows -o "$fixture/div.exe" hack/testdata/reference-window.c -lgdi32
session=$(OPENDIVINE_GAMEDATA="$fixture" bash hack/reference.sh start)
trap 'bash hack/reference.sh stop "$session"; rm -rf -- "$fixture"' EXIT
bash hack/reference.sh capture "$session"
bash hack/reference.sh click "$session" 512 538 3 0.25
bash hack/reference.sh key "$session" Escape

# Sample away from the pointer. A second click turns the window red.
convert "$session"/*.png -format '%[hex:p{512,576}]\n' info: | diff -u - <(printf '%s\n' \
    0000B4 0000B4 00B400 00B400 00B400 0000B4)
echo 'Test window received one click across three captures and returned on Escape.'
