# Paired visual playtests

This optional Linux runner asks a local vision model to pursue the same objective independently in Wine and OpenDivine.
The model may choose different inputs or reach different endpoints.
Treat its comparisons as leads, not test failures.
For repeatable inputs without a model, use the [Docker replay](SKILL.md#replay-the-warrior-opening).

## Run one scenario

Run from the repository root with a clean English install containing `div.exe` and no user saves.
Unlike the Docker replay, the suite runs trusted programs directly on the host with temporary game copies, separate homes and private Xvfb displays.
It checks for 6 GiB free in `/tmp` and on the suite volume before each attempt.

Install Bash 5, GNU coreutils, util-linux, Wine with 32-bit support, Xvfb with `xvfb-run`, xauth, xdotool and ImageMagick with `import` and `convert`.
Use a trusted local OpenAI-compatible server supporting `/v1/chat/completions`, multiple inline images and JSON schema responses.
The server receives screenshots, objectives and recent action descriptions.
Set `-model` if its model ID differs from `Qwen4-35B-A3B`.

```fish
set -gx OPENDIVINE_GAMEDATA /path/to/clean/install
set server http://127.0.0.1:8000
mkdir -p _build
go build -buildvcs=false -o _build/playtest-game .
go run ./hack/research -list
go run ./hack/research -server $server -game _build/playtest-game \
    -suite _build/creator -scenario creator-warrior -budget 15m
```

Choose a new suite directory for `-scenario basement-exit` or omit `-scenario` to run the full queue.
The default is one round with an eight-hour budget.
Use `-rounds 3` to repeat attempts.
A pending desktop command can outlast the deadline.

## Review and resume

Serve just the generated report on loopback and open <http://127.0.0.1:8081/>:

```fish
python3 -m http.server 8081 --bind 127.0.0.1 --directory _build/creator/report
```

Check the screenshots and `_build/reference.*/actions.log` before drawing conclusions.
The reviewer sees the last two distinct frames from each game.
An `unclear` result can mean different endpoints, and `failed` can indicate a desktop or model error.
Keep captures, logs, saves and game data out of Git and off the public site.

Repeat the same command to resume from the last completed side of a pair.
The runner pins the binary hash, model ID and scenario queue in `manifest.json`.
Choose a fresh suite directory when changing these, the game install or model weights.
Within a run, the runner reuses setup inputs only for the same game and hands control back to the model on a visual mismatch.
A new process learns setup routes again rather than executing inputs from disk.

To observe a fixed Wine route with the model, inspect `hack/testdata/bedside.route` and run:

```fish
bash hack/reference-route.sh $server < hack/testdata/bedside.route
```

`go test ./hack/research` uses synthetic images and a stub server without either game or a vision model.
With Wine and `i686-w64-mingw32-gcc`, `bash hack/reference-test.sh` checks one click across multiple captures and Escape using a synthetic window.
