// SPDX-License-Identifier: GPL-3.0-only

package nsound

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"

	"grono.dev/opendivine/pkg/assets/soundcmp"
)

type Steps struct {
	Walk, Run Event
}

// ReadSteps resolves the inclusive floor tile ranges in global.cmp.
func ReadSteps(global io.ReaderAt) (map[int16]Steps, error) {
	archive, err := soundcmp.Open(global)
	if err != nil {
		return nil, err
	}

	data, err := archive.Read("dat/tiles.dat")
	if err != nil {
		return nil, err
	}

	text := string(data)
	variables := regexp.MustCompile(`(?m)^\s*var\s+"(\w+)"\s*,\s*"(\d+)"`)
	events := make(map[string]Event)

	for _, m := range variables.FindAllStringSubmatch(text, -1) {
		id, err := strconv.ParseUint(m[2], 10, 32)
		if err != nil {
			return nil, err
		}
		// stonerun is declared twice. Only the first ID has samples.
		if _, ok := events[m[1]]; !ok {
			events[m[1]] = Event(id)
		}
	}

	ranges := regexp.MustCompile(`(?m)^\s*set range (\d+),\s*(\d+)\s+set sound (\w+)\s+set runsound (\w+)`)
	tiles := make(map[int16]Steps)

	for _, m := range ranges.FindAllStringSubmatch(text, -1) {
		lo, err1 := strconv.Atoi(m[1])
		hi, err2 := strconv.Atoi(m[2])

		steps := Steps{Walk: events[m[3]], Run: events[m[4]]}
		if err1 != nil || err2 != nil || lo > hi || hi > 32767 || steps.Walk == 0 || steps.Run == 0 {
			return nil, fmt.Errorf("invalid footstep range %q", m[0])
		}

		for i := lo; i <= hi; i++ {
			tiles[int16(i)] = steps
		}
	}

	if len(tiles) == 0 {
		return nil, errors.New("no footstep ranges in tiles.dat")
	}

	return tiles, nil
}
