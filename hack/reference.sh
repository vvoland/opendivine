#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Exercise the original game on a private display, never in the install.
set -euo pipefail

usage() {
    echo "Usage: $0 [start [--trace-audio] | native BINARY | capture DIR [COUNT DELAY] | {move|click} DIR X Y [COUNT DELAY] | drag DIR X Y X2 Y2 | key DIR KEY [COUNT DELAY] | stop DIR]" >&2
    exit 2
}

wait_for() {
    local deadline=$((SECONDS + $1))
    shift
    until test "$@"; do
        if [[ -d $out/stopped ]] || ((SECONDS >= deadline)); then
            echo "Session stopped or timed out; inspect $out/wine.log and captures" >&2
            exit 1
        fi
        sleep 0.1
    done
}

action=${1:-menu}
native=
case $action in
    menu) (($# <= 1)) || usage ;;
    start) (($# == 1)) || [[ $# == 2 && $2 == --trace-audio ]] || usage ;;
    native)
        [[ $# == 2 && -f $2 && -x $2 ]] || usage
        native=$(realpath "$2")
        ;;
    move | click | drag | key | capture | stop)
        out=${2:-}
        [[ $out =~ ^_build/reference\.[[:alnum:]]{6}$ && -d $out/ready && ! -d $out/stopped ]] || usage
        shift 2
        input=()
        delay=2
        case $action in
            move | click | drag)
                [[ ${1:-} =~ ^[0-9]{1,4}$ && ${2:-} =~ ^[0-9]{1,3}$ ]] || usage
                ((10#$1 < 1024 && 10#$2 < 768)) || usage
                input=("$((10#$1))" "$((10#$2))")
                shift 2
                if [[ $action == drag ]]; then
                    [[ $# == 2 && $1 =~ ^[0-9]{1,4}$ && $2 =~ ^[0-9]{1,3}$ ]] || usage
                    ((10#$1 < 1024 && 10#$2 < 768)) || usage
                    input+=("$((10#$1))" "$((10#$2))")
                    shift 2
                    delay=1
                fi
                ;;
            key)
                [[ ${1:-} =~ ^[a-zA-Z0-9_]+$ ]] || usage
                input=("$1")
                shift
                ;;
            capture) delay=0 ;;
            stop) (($# == 0)) || usage ;;
        esac
        if (($#)); then
            [[ $# == 2 && $1 =~ ^([1-9]|1[0-9]|20)$ && $2 =~ ^([01](\.[0-9]{1,3})?|2)$ ]] || usage
            delay=$2
        fi

        # Publish one complete request. Never resend an input on timeout.
        exec 9<"$out"
        flock -n 9 || {
            echo 'Session busy' >&2
            exit 1
        }
        [[ ! -e $out/request && ! -d $out/stopped ]] || exit 1
        request=$(mktemp _build/command.XXXXXX)
        echo "$action ${1:-1} $delay ${input[*]}" >"$request"
        chmod 644 "$request"
        mv -T "$request" "$out/request"
        if [[ $action == stop ]]; then
            wait_for 20 -d "$out/stopped"
        else
            wait_for 155 ! -e "$out/request"
            images=("$out"/[0-9][0-9][0-9][0-9].png)
            echo "${images[-1]}"
        fi
        exit 0
        ;;
    *) usage ;;
esac

data=${OPENDIVINE_GAMEDATA:-./gamedata}
if [[ ! -f $data/div.exe ]]; then
    echo "Missing $data/div.exe; set OPENDIVINE_GAMEDATA to the game directory" >&2
    exit 1
fi
tools=(xvfb-run xauth xdotool import flock setsid)
if [[ -z $native ]]; then
    tools+=(wine wineboot wineserver convert)
fi
if [[ ${RECORD_REPLAY:-0} == 1 ]]; then
    if [[ ! ${REPLAY_FPS:-15} =~ ^(15|30|60)$ ]]; then
        echo 'REPLAY_FPS must be 15, 30 or 60' >&2
        exit 1
    fi
    tools+=(ffmpeg)
fi
for tool in "${tools[@]}"; do
    if ! command -v "$tool" >/dev/null; then
        echo "Missing $tool; on Debian amd64 run bash hack/install-deps.sh wine as root" >&2
        exit 1
    fi
done

mkdir -p _build
out=$(mktemp -d _build/reference.XXXXXX)
echo "Reference captures: $out" >&2
work=$(mktemp -d /tmp/opendivine.XXXXXX)
trap 'rm -rf -- "$work"' EXIT
# Run against a standalone copy without saves or links to the live install.
mkdir "$work/game"
files=()
for path in "$data"/*; do
    name=${path##*/}
    case ${name,,} in
        save | saves | savegames | capture) continue ;;
    esac
    files+=("$path")
done
timeout 180 cp -R --reflink=auto -- "${files[@]}" "$work/game/"
link=$(find "$work/game" -type l -print -quit)
if [[ -n $link ]]; then
    echo "Expected a standalone game installation, found symlink: $link" >&2
    exit 1
fi
if [[ -n $native ]]; then
    install -m 755 "$native" "$work/native"
    native=$work/native
    echo 'pcm.!default { type null }' >"$work/alsa.conf"
elif [[ ${2:-} == --trace-audio ]]; then
    # Breakpoint addresses and register layouts are specific to this build.
    expected=cd9f7a07c7a605c21052b3517346c7a63083063fb491276a3e4c9836c9b42a67
    if [[ $(sha256sum "$work/game/div.exe") != "$expected "* ]]; then
        echo 'Unknown div.exe build; refusing to set audio breakpoints' >&2
        exit 1
    fi
    command -v winedbg >/dev/null
    command -v python3 >/dev/null
    cp hack/reference-audio.py "$work/trace.py"
fi
exec 3>"$out/wine.log"
runner=()
if ((EUID == 0)); then
    chown -R nobody "$work"
    # Let the checkout's group inspect captures without running Wine as root.
    chown nobody:"$(stat -c %g .)" "$out"
    chmod 2750 "$out"
    runner=(runuser -u nobody --)
fi

# The session owns cleanup, even after the starting shell has exited.
run() {
    trap 'rm -rf -- "$work"; mkdir stopped' EXIT
    cd "$out"
    setsid --wait "${runner[@]}" env -i PATH="$PATH" HOME="$work" WINEPREFIX="$work/prefix" WINEARCH=win32 LIBGL_ALWAYS_SOFTWARE=1 \
        RECORD_REPLAY="${RECORD_REPLAY:-0}" REPLAY_FPS="${REPLAY_FPS:-15}" \
        timeout -k 10 "$1" xvfb-run -a -s '-screen 0 1024x768x24' bash -seu -- "$action" "$native" \
        <"$OLDPWD/hack/reference-session.sh" >&3 2>&1
}

if [[ $action == menu ]]; then
    run 90
    echo 'Menu changed on click and returned on Escape.'
else
    (
        trap '' HUP
        run 1800
    ) </dev/null >/dev/null 2>&1 &
    trap - EXIT
    wait_for 90 -d "$out/ready"
    echo "$out"
fi
