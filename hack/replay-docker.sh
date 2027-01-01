#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
# Run from the checkout containing hack/reference*.sh. No desktop or network.
set -euo pipefail

image=opendivine-replay:local
if [[ $# == 1 && $1 == build ]]; then
    exec timeout 600 docker build -t "$image" - <hack/Dockerfile.replay
fi

mounts=()
args=()
case ${1:-} in
    original) [[ $# == 1 ]] || exit 2 ;;
    native)
        [[ $# == 2 && -x $2 && -f $2 ]] || exit 2
        mounts+=(--mount "type=bind,src=$(realpath "$2"),dst=/native,readonly")
        args+=(/native)
        ;;
    *)
        echo "Usage: bash $0 build | original | native BINARY" >&2
        exit 2
        ;;
esac

data=$(realpath "${OPENDIVINE_GAMEDATA:-gamedata}")
test -r "$data/div.exe"
for file in reference.sh reference-session.sh reference-opening.sh; do
    mounts+=(--mount "type=bind,src=$PWD/hack/$file,dst=/replay/hack/$file,readonly")
done
mkdir -p _build
out=$(mktemp -d "_build/$1.XXXXXX")
echo "Captures: $out"
# Bound the container itself, even if the calling terminal goes away.
exec docker run --rm --init --network none --cap-drop ALL --security-opt no-new-privileges \
    --user "$(id -u):$(id -g)" --shm-size 512m --env RECORD_REPLAY=1 \
    --env OPENING_ROUTE \
    --mount "type=bind,src=$data,dst=/replay/gamedata,readonly" \
    --mount "type=bind,src=$PWD/$out,dst=/replay/_build" "${mounts[@]}" \
    "$image" timeout -k 15 420 bash hack/reference-opening.sh "${args[@]}"
