# SPDX-License-Identifier: GPL-3.0-only
"""Consume OpenDivine's headless ALSA stream at playback speed, without recording it."""

import sys
import time

rate, channels, bits = map(int, sys.argv[1:])
bytes_per_second = rate * channels * bits // 8
print(f"audio meter: {rate} Hz, {channels} channels, {bits} bits", file=sys.stderr)
start = deadline = time.monotonic()
active = False
last_signal = start
while chunk := sys.stdin.buffer.read(4096):
    # A null ALSA device accepts the entire clip immediately. Pace the pipe
    # so voice completion and cutscene transitions follow the sample clock.
    now = time.monotonic()
    deadline = max(now, deadline) + len(chunk) / bytes_per_second
    if chunk.count(0) != len(chunk):
        last_signal = now
        if not active:
            print(f"audio meter: {now - start:.3f}s signal", file=sys.stderr)
            active = True
    elif active and now - last_signal >= 0.15:
        print(f"audio meter: {now - start:.3f}s silence", file=sys.stderr)
        active = False
    time.sleep(max(0, deadline - time.monotonic()))
