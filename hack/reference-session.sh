#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Run only via reference.sh, inside xvfb-run in the capture directory.
set -euo pipefail

[[ $HOME == /tmp/opendivine.?????? && ${WINEPREFIX:-} == "$HOME/prefix" && $EUID != 0 ]] || exit 1
umask 027
export LC_ALL=C
start=${EPOCHREALTIME/./}
frame=0
log() {
    local ms=$(((${EPOCHREALTIME/./} - start) / 1000))
    printf '%8d ms  %s\n' "$ms" "$*" >>actions.log
}

capture() {
    frame=$((frame + 1))
    printf -v image '%04d.png' "$frame"
    log "capture $image"
    timeout 5 import -window root "$image"
}

finish() {
    if (($? != 0)); then
        log 'failure' || true
        timeout 5 import -window root failure.png || true
    fi
    timeout 5 wineserver -k || true
}
trap finish EXIT
trap 'exit 1' TERM

move() {
    log "move $1 $2"
    xdotool mousemove "$1" "$2"
}

click() {
    move "$1" "$2"
    sleep 0.5
    log "click $1 $2"
    xdotool mousedown 1 sleep 0.2 mouseup 1
}

key() {
    log "key $1"
    xdotool key "$1"
}

log start
if [[ -f $HOME/trace.py ]]; then
    # Give headless Wine a playback device without touching host audio.
    export ALSA_CONFIG_PATH="$HOME/alsa.conf"
    echo 'pcm.!default { type null hint { show on description "Default output" } }' >"$ALSA_CONFIG_PATH"
fi
timeout 30 wineboot -i </dev/null
(cd "$HOME/game" && exec wine explorer /desktop=Reference,1024x768 div.exe) </dev/null &
for _ in {1..30}; do
    if xdotool search --onlyvisible --name '^Divinity - Error$' >/dev/null; then
        # Decline the reset offered after an unclean shutdown.
        click 515 445
    fi
    if xdotool search --onlyvisible --name '^Divinity$' >/dev/null; then
        break
    fi
    sleep 1
done
xdotool search --onlyvisible --name '^Divinity$'

# Compare the View Intro row, away from the mouse cursor.
row() {
    convert "$image" -crop 200x30+412+575 -format '%#' info:
}
# The loading screen can outlast the initial movies. Wait for bright text
# in the menu row, not just a visible game window or a fixed sleep.
deadline=$((SECONDS + 55))
sleep 16
while true; do
    ready=$(timeout 5 import -window root -crop 200x30+412+575 -format '%[fx:maxima>0.6]' info:)
    [[ $ready == 1 ]] && break
    ((SECONDS < deadline)) || exit 1
    sleep 1
done
capture
if [[ $1 == menu ]]; then
    ln "$image" menu.png
    before=$(row)
    click 512 538
    sleep 2
    capture
    ln "$image" click.png
    options=$(row)
    key Escape
    sleep 2
    capture
    ln "$image" escape.png
    after=$(row)
    if [[ $before == "$options" || $after != "$before" ]]; then
        echo 'Expected a menu change on click and a return on Escape' >&2
        exit 1
    fi
    exit 0
fi

if [[ -f $HOME/trace.py ]]; then
    python3 -u "$HOME/trace.py" "$start" >audio.log &
    tracer=$!
    for _ in {1..100}; do
        kill -0 "$tracer"
        [[ ! -e audio-ready ]] || break
        sleep 0.1
    done
    test -e audio-ready
fi
mkdir ready
while true; do
    deadline=$((SECONDS + 600))
    until [[ -f request ]]; do
        if [[ -n ${tracer:-} ]]; then kill -0 "$tracer"; fi
        ((SECONDS < deadline)) || exit 1
        sleep 0.1
    done
    read -r action count delay x y x2 y2 <request
    case $action in
        move) move "$x" "$y" ;;
        click) click "$x" "$y" ;;
        drag)
            log "drag $x $y $x2 $y2"
            xdotool mousemove "$x" "$y" sleep 0.3 mousedown 1 sleep 0.3
            for i in {1..15}; do
                xdotool mousemove "$((x + (x2 - x) * i / 15))" "$((y + (y2 - y) * i / 15))" sleep 0.04
            done
            xdotool sleep 0.2 mouseup 1
            ;;
        key) key "$x" ;;
        capture) ;;
        stop)
            log stop
            exit 0
            ;;
        *) exit 1 ;;
    esac
    for ((i = 0; i < count; i++)); do
        sleep "$delay"
        capture
    done
    rm request
done
