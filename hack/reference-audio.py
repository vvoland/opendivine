# SPDX-License-Identifier: GPL-3.0-only
"""Trace the private reference session's sound manager, including cache hits."""

import re
import subprocess
import sys
import time
from pathlib import Path


def command(text):
    if text:
        debugger.stdin.write((text + "\n").encode())
        debugger.stdin.flush()
    reply = bytearray()
    while not reply.endswith(b"Wine-dbg>"):
        b = debugger.stdout.read(1)
        if not b:
            sys.exit("Wine debugger exited")
        reply.extend(b)
    return reply[:-9].decode(errors="replace").strip()


def words(address, count):
    reply = command(f"x /{count}x {address}")
    values = re.findall(r"\b[0-9a-fA-F]{8}\b", reply)
    if len(values) != count:
        sys.exit(f"Unexpected Wine memory display: {reply}")
    return [int(value, 16) for value in values]


start = int(sys.argv[1])
listing = subprocess.check_output(["winedbg", "--command", "info proc"], text=True)
pid, = re.findall(r"(?im)^\s*([0-9a-f]+)\s+\d+\s+.*'div\.exe'", listing)
debugger = subprocess.Popen(["winedbg"], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            stderr=subprocess.STDOUT)
command("")
print(command(f"attach {int(pid, 16)}"))
# After the sound-class lookup, ESI points to the domain and three key
# words at +4. PlayVoice takes a pointer to the requested name on the stack.
for index, address in enumerate(("0x548b12", "0x54aa90"), 1):
    response = command(f"break *{address}")
    if f"Breakpoint {index} at" not in response:
        sys.exit(response)
    print(response)
Path("audio-ready").touch()
while True:
    stop = command("cont")
    ms = (time.time_ns() // 1000 - start) // 1000
    if "Stopped on breakpoint 1 at" in stop:
        key = words("$esi+4", 4)
        caller = words("$esp+80", 1)[0]
        print(f"{ms:8d} ms  sound {tuple(key)} from {caller:#x}")
    elif "Stopped on breakpoint 2 at" in stop:
        caller, name = words("$esp", 2)
        path = command(f"x /s {name:#x}")
        print(f"{ms:8d} ms  voice {path} from {caller:#x}")
    else:
        sys.exit(f"Unexpected debugger stop: {stop}")
