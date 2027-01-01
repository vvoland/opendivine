#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Replay a route on a fresh private Wine desktop. Only the route supplies input;
# vision can confirm a checkpoint or stop the run, never issue a command.
set -euo pipefail

if [[ $# != 1 && $# != 2 ]]; then
    echo "Usage: bash $0 SERVER [MODEL] < hack/testdata/bedside.route" >&2
    exit 2
fi
server=$1
model=()
if [[ $# == 2 ]]; then model=(-model "$2"); fi
mkdir -p _build
work=$(mktemp -d _build/route.XXXXXX)
trap 'rm -rf -- "$work"' EXIT
go build -buildvcs=false -o "$work/look" ./hack/research
session=$(bash hack/reference.sh start)
trap 'rm -rf -- "$work"; bash hack/reference.sh stop "$session" </dev/null' EXIT
frame=$session/0001.png
printf 'Session: %s\n' "$session"

look() {
    local region=$1 question=$2 source=$frame answer
    if [[ $region != full ]]; then
        [[ $region =~ ^[0-9]{1,4}x[0-9]{1,4}\+[0-9]{1,4}\+[0-9]{1,4}$ ]] || return 2
        source=$work/crop.png
        convert "$frame" -crop "$region" +repage -resize 200% "$source"
    fi
    answer=$("$work/look" -server "$server" "${model[@]}" -image "$source" "$question" </dev/null)
    printf '%s %s: %s\n' "${frame##*/}" "$region" "$answer" | tee -a "$session/observations.log"
    [[ $action != expect || ${answer^^} == *"${token^^}"* ]]
}

while read -r action args || [[ -n $action ]]; do
    case $action in
        '' | '#'*) continue ;;
        click | move | key | capture)
            read -ra input <<<"$args"
            frame=$(bash hack/reference.sh "$action" "$session" "${input[@]}" </dev/null)
            ;;
        expect | observe)
            read -r region question <<<"$args"
            [[ -n $question ]] || exit 2
            if [[ $action == expect ]]; then
                read -r token question <<<"$question"
                [[ -n $question ]] || exit 2
                question="Transcribe only visible text. $question"
            fi
            look "$region" "$question"
            ;;
        *)
            echo "Unknown route step: $action" >&2
            exit 2
            ;;
    esac
done
printf 'Route completed: %s\n' "$frame"
