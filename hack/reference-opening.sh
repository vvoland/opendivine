#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Replay the English warrior opening at 1024x768. No model or live desktop.
# Set OPENING_ROUTE=chest to take the cellar gold instead of visiting Joram.
# Set OPENING_ROUTE=healing to try paying Joram instead of declining.
set -euo pipefail

case $# in
    0)
        new_y=385
        session=$(bash hack/reference.sh start)
        ;;
    1)
        # The original New row overlaps Load Game in the native menu.
        new_y=352
        session=$(bash hack/reference.sh native "$1")
        ;;
    *)
        echo "Usage: bash $0 [OPENDIVINE_BINARY]" >&2
        exit 2
        ;;
esac
trap 'bash hack/reference.sh stop "$session"' EXIT

# The menu can remain visible for several seconds after New Game. Wait for
# the light Cancel button and the empty, then occupied, portrait rectangle.
wait_for_creator() {
    local state=$1 deadline=$((SECONDS + 60)) cancel portrait
    while true; do
        cancel=$(convert "$frame" -crop 36x22+31+708 +repage -format '%[fx:mean>0.35]' info:)
        portrait=$(convert "$frame" -crop 45x60+488+575 +repage -format '%[fx:mean>0.16]' info:)
        if [[ $cancel == 1 && $portrait == "$state" ]]; then
            echo "Creator portrait=$state: $frame"
            return
        fi
        if ((SECONDS >= deadline)); then
            echo "Timed out waiting for creator portrait=$state: $frame" >&2
            return 1
        fi
        frame=$(bash hack/reference.sh capture "$session" 1 1)
    done
}

frame=$(bash hack/reference.sh click "$session" 512 "$new_y" 1 2)
wait_for_creator 0
frame=$(bash hack/reference.sh click "$session" 278 330 1 2)
wait_for_creator 1
frame=$(bash hack/reference.sh click "$session" 963 720 10 2)
# A selected warrior does not guarantee that Accept registered. Reject
# the creator's bright Cancel button and blank loading frames before walking.
dark=$(convert "$frame" -crop 36x22+31+708 +repage -format '%[fx:mean<0.05]' info:)
lit=$(convert "$frame" -crop 138x160+442+304 +repage -format '%[fx:mean>0.08]' info:)
if [[ $dark != 1 || $lit != 1 ]]; then
    echo "Expected dark margin and lit cellar center after Accept: $frame" >&2
    exit 1
fi
echo "Bed: $frame"

# Walk around the end of the wall, then turn north. The native
# follow camera puts the warrior's world position 28 px below center.
offset=0
if [[ $# == 1 ]]; then offset=28; fi
step() {
    frame=$(bash hack/reference.sh click "$session" "$2" "$(($3 + offset))" 2 1.5)
    echo "$1: $frame"
}
step Corner 352 480
if [[ ${OPENING_ROUTE:-healing} == chest ]]; then
    step Chest 414 462
    # Inventory clicks are screen coordinates in both builds. Click the
    # empty space first to distinguish an item hit from taking everything.
    frame=$(bash hack/reference.sh click "$session" 170 206 1 1)
    echo "Empty space: $frame"
    frame=$(bash hack/reference.sh click "$session" 282 206 2 1.5)
    echo "Coins: $frame"
    frame=$(bash hack/reference.sh click "$session" 266 339 2 1.5)
    echo "Close: $frame"
    if [[ $# == 0 ]]; then
        step Lid 470 369
        step Reopen 470 369
    else
        step Lid 470 412
        step Reopen 470 412
    fi
    exit 0
fi
step Wall 384 384
step Alcove 448 320
if [[ $# == 0 ]]; then
    # In the original the warrior is still south of the ladder here.
    step Approach 525 222
    step Climb 536 328
else
    step Climb 525 222
fi
step Descend 536 328

# The first landing is the control: stay at the hatch without walking
# toward the table. On the second landing, head around the partition.
step Revisit 557 222
step Table 352 464

# Stay outside the reply list, then choose the third reply, not the first.
frame=$(bash hack/reference.sh click "$session" 512 436 1 1)
echo "Outside dialogue: $frame"
reply() {
    frame=$(bash hack/reference.sh click "$session" "$2" "$3" 2 1.5)
    echo "$1: $frame"
}
if [[ $# == 0 ]]; then
    reply Leave 350 650
    reply Thanks 350 650
    reply Goodbye 350 687
else
    reply Leave 137 708
    reply Thanks 137 684
    reply Goodbye 137 708
fi

# Round the partition after the farewell. Check for a quiet approach
# before clicking the healer directly for his return greeting.
step Around 448 404
if [[ $# == 0 ]]; then
    # Joram sometimes walks down to the table. Look for his light tunic
    # at either stop: a click on the empty floor sends the hero walking.
    near=$(convert "$frame" -crop 16x16+472+265 +repage -format '%[fx:mean>0.25]' info:)
    far=$(convert "$frame" -crop 16x16+504+144 +repage -format '%[fx:mean>0.08]' info:)
    if [[ $near == 1 ]]; then
        step Talk 480 273
    elif [[ $far == 1 ]]; then
        step Talk 512 160
    else
        echo "No healer at either stop: $frame" >&2
        exit 1
    fi
    reply Heal 350 630
else
    step Talk 512 160
    reply Heal 137 684
fi
if [[ ${OPENING_ROUTE:-cancel} == healing ]]; then
    reply AcceptFee 480 406
    reply Dismiss 512 400
else
    reply CancelFee 544 406
fi
# A visible reply list doesn't guarantee that it accepts input again.
if [[ $# == 0 ]]; then
    reply Village 350 605
    reply Troubles 350 640
    reply Farewell 350 716
else
    reply Village 137 684
    reply Troubles 137 662
    reply Farewell 137 707
fi
# Open Questlog, event -24 in the installed keylist.txt.
frame=$(bash hack/reference.sh key "$session" q 2 1.5)
echo "Journal: $frame"
frame=$(bash hack/reference.sh key "$session" q 1 1.5)
echo "Close journal: $frame"
if [[ $# == 0 ]]; then
    reply Book 426 711
else
    frame=$(bash hack/reference.sh key "$session" q 2 1.5)
    echo "Reopen journal: $frame"
fi
