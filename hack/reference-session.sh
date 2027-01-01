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
    if [[ -n ${recorder:-} ]]; then
        printf q >&8
        wait "$recorder" || true
    fi
    if [[ -n ${game_pid:-} ]]; then
        kill "$game_pid" 2>/dev/null || true
    else
        timeout 5 wineserver -k || true
    fi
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
    xdotool keydown "$1" sleep 0.15 keyup "$1"
}

log start
if [[ $1 == native ]]; then
    ALSA_CONFIG_PATH="$HOME/alsa.conf" XDG_CONFIG_HOME="$HOME" "$2" -gamedata "$HOME/game" -w 1024 -h 768 -zoom 1 -class warm </dev/null &
    game_pid=$!
    sleep 5
    kill -0 "$game_pid"
    capture
else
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

    # Wait for bright menu text: the window can appear before the movies end.
    deadline=$((SECONDS + 55))
    sleep 16
    while true; do
        ready=$(timeout 5 import -window root -crop 200x30+412+575 -format '%[fx:maxima>0.6]' info:)
        [[ $ready == 1 ]] && break
        ((SECONDS < deadline)) || exit 1
        sleep 1
    done
    capture
fi

if [[ $1 == menu ]]; then
    # Compare the View Intro row, away from the mouse cursor.
    row() {
        convert "$image" -crop 200x30+412+575 -format '%#' info:
    }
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

if [[ ${RECORD_REPLAY:-0} == 1 ]]; then
    log "record replay.mp4 at $REPLAY_FPS fps"
    # Send FFmpeg its normal quit command before Xvfb exits. A second
    # interrupt during shutdown can leave the MP4 without a trailer.
    mkfifo "$HOME/recorder"
    exec 8<>"$HOME/recorder"
    ffmpeg -stdin -loglevel error -f x11grab -video_size 1024x768 -framerate "$REPLAY_FPS" \
        -i "$DISPLAY" -an -c:v libx264 -threads 2 -preset veryfast -pix_fmt yuv420p \
        -t 420 -movflags +faststart replay.mp4 <&8 &
    recorder=$!
    # Do not accept inputs if the recorder failed to open the private display.
    for _ in {1..100}; do
        kill -0 "$recorder"
        [[ ! -s replay.mp4 ]] || break
        sleep 0.1
    done
    test -s replay.mp4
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
