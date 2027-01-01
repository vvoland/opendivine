#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-only
"""Inspect local gameplay recordings (FFmpeg) and screenshots (ImageMagick)."""

import argparse
import math
from pathlib import Path
import subprocess
import sys


def shift(before, after, width, height, radius):
    """Estimate screen-space translation using the same interior samples at every offset."""
    if radius < 0:
        raise ValueError("search radius cannot be negative")
    if min(width, height) <= 2 * radius:
        raise ValueError("choose a larger crop or smaller search radius")
    step = max(1, math.isqrt(width * height // 500))
    samples = [(y * width + x, before[y * width + x])
               for y in range(radius, height - radius, step)
               for x in range(radius, width - radius, step)]

    # Cap outliers so a moving actor doesn't dominate a background match.
    def score(dx, dy):
        offset = dy * width + dx
        return sum(min(32, abs(value - after[i + offset])) for i, value in samples)

    offsets = range(-radius, radius + 1)
    matches = sorted((score(x, y), abs(x) + abs(y), x, y) for y in offsets for x in offsets)
    error, _, dx, dy = matches[0]
    if radius and matches[1][0] == error:
        quality = "ambiguous"
    elif radius and max(abs(dx), abs(dy)) == radius:
        quality = "at-limit"
    else:
        quality = ""
    return dx, dy, error / len(samples), quality


def compare(args):
    def read(path):
        cmd = ["convert", path.resolve(), *crop, "-depth", "8", "-format", "%w %h\n",
               "-write", "info:-", "gray:-"]
        header, data = subprocess.check_output(cmd).split(b"\n", 1)
        return tuple(map(int, header.split())), data

    crop = ["-crop", args.crop, "+repage"] if args.crop else []
    size, before = read(args.first)
    other, after = read(args.second)
    if size != other:
        raise ValueError("use matching image dimensions or --crop")
    w, h = size
    dx, dy, score, quality = shift(before, after, w, h, args.align)
    print(f"second relative to first: {dx:+d},{dy:+d} px; sampled error {score:.2f}")
    if quality:
        raise ValueError(f"alignment {quality}; change the crop, radius or omit --align")

    # Only compare the overlapping pixels. Preserve native scale and raw RGB differences.
    def panel(path, x, y):
        area = f"{w-abs(dx)}x{h-abs(dy)}+{max(0, x)}+{max(0, y)}"
        return ["(", path.resolve(), *crop, "-crop", area, "+repage", ")"]

    return subprocess.check_output([
        "convert", *panel(args.first, -dx, -dy), *panel(args.second, dx, dy),
        "(", "-clone", "0,1", "-compose", "difference", "-composite", ")",
        "-compose", "over", "+append", "png:-"])


def video(args):
    cmd = ["ffmpeg", "-nostdin", "-v", "error", "-ss", str(args.start), "-i", args.video.resolve(), "-an"]
    filters = []
    if args.crop:
        w, h, x, y = args.crop
        filters.append(f"crop={w}:{h}:{x}:{y}:exact=1")
    if args.command == "sheet":
        filters.extend([f"fps={args.fps}", "scale=300:-2", "tile=4x4:padding=2"])
        return subprocess.check_output(cmd + ["-vf", ",".join(filters), "-frames:v", "1", "-c:v", "png", "-f", "image2pipe", "-"])

    # Stream one grayscale frame at a time without resampling the recording.
    filters.append("format=gray")
    cmd.extend(["-vf", ",".join(filters), "-frames:v", str(args.frames), "-fps_mode", "passthrough",
                "-c:v", "pgm", "-f", "image2pipe", "-"])
    print("frame,dx,dy,sampled_error,warning")
    previous = None
    count = 0
    with subprocess.Popen(cmd, stdout=subprocess.PIPE) as process:
        stream = process.stdout
        while header := stream.readline():
            width, height = map(int, stream.readline().split())
            if header != b"P5\n" or stream.readline() != b"255\n":
                raise ValueError("expected 8-bit PGM frames")
            pixels = stream.read(width * height)
            if len(pixels) != width * height:
                raise ValueError("incomplete frame")
            if previous is not None:
                dx, dy, score, warning = shift(previous, pixels, width, height, args.radius)
                print(f"{count},{dx},{dy},{score:.2f},{warning}")
            previous = pixels
            count += 1
    if process.returncode or count < 2:
        raise ValueError("need at least two decoded frames; check the recording and start time")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    pair = commands.add_parser("compare", help="write first, second and absolute difference side by side")
    pair.add_argument("first", type=Path)
    pair.add_argument("second", type=Path)
    pair.add_argument("output", type=Path, help="new PNG")
    pair.add_argument("--crop", metavar="WxH+X+Y")
    pair.add_argument("--align", type=int, default=0, help="search radius in pixels; default: no alignment")
    sheet = commands.add_parser("sheet", help="write a 4 by 4 contact sheet in playback order")
    motion = commands.add_parser("motion", help="estimate frame-to-frame motion in pixels (CSV)")
    for sub in (sheet, motion):
        sub.add_argument("video", type=Path)
        sub.add_argument("--start", type=float, default=0, help="seconds into recording")
        sub.add_argument("--crop", type=int, nargs=4, metavar=("W", "H", "X", "Y"))
    sheet.add_argument("output", type=Path, help="new PNG")
    sheet.add_argument("--fps", type=float, default=2, help="samples per second")
    motion.add_argument("--frames", type=int, default=60)
    motion.add_argument("--radius", type=int, default=6, help="search radius in pixels")
    args = parser.parse_args()
    if args.command == "motion":
        video(args)
        return
    png = compare(args) if args.command == "compare" else video(args)
    if not png:
        raise ValueError("no output; check the recording and start time")
    with args.output.open("xb") as f:
        f.write(png)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
