// SPDX-License-Identifier: GPL-3.0-only

// Package nsound reads sound effects from sound/nsound.dat.
package nsound

import (
	"encoding/binary"
	"io"
	"math"
	"strings"
)

type Event uint32

const (
	Use   Event = 0 // also open
	Close Event = 1
	Break Event = 4
	Move  Event = 5 // item transfer
)

type Domain uint32

const (
	Objects Domain = 0
	Actors  Domain = 1
	UI      Domain = 2
	Story   Domain = 7
)

type Key struct {
	Domain Domain
	Object int
	Event  Event
}

type Variant struct {
	Path           string
	Volume, Weight float64
}

type Bank map[Key][]Variant

// Decode retains object one-shots, shared actor footsteps, UI and story sounds.
// Other domains can have the same object and event numbers.
func Decode(data []byte) (Bank, error) {
	bank := make(Bank)
	u32 := binary.LittleEndian.Uint32

	for len(data) > 0 {
		if len(data) < 64 {
			return nil, io.ErrUnexpectedEOF
		}

		key := Key{Object: int(u32(data[4:])), Event: Event(u32(data[12:]))}
		key.Domain = Domain(u32(data))
		keep := false

		switch key.Domain {
		case Objects:
			keep = key.Event == Use || key.Event == Close || key.Event == Break || key.Event == Move
		case Actors:
			// tiles.dat references shared actor events from 1000 onward.
			keep = key.Object == 0 && key.Event >= 1000
		case UI, Story:
			keep = true
		}

		keep = keep && u32(data[8:]) == 0
		gain := math.Float32frombits(u32(data[24:]))
		weighted := u32(data[44:]) == 2
		count := u32(data[60:])
		data = data[64:]

		size := 12 // max/min distance and volume
		if weighted {
			size += 4
		}

		var variants []Variant

		for range count {
			if len(data) < 4+size {
				return nil, io.ErrUnexpectedEOF
			}

			n := u32(data)

			data = data[4:]
			if uint64(n) > uint64(len(data)-size) {
				return nil, io.ErrUnexpectedEOF
			}

			path, params := data[:n], data[n:]
			data = params[size:]

			if !keep {
				continue
			}

			volume := gain * math.Float32frombits(u32(params[8:]))

			weight := float32(1)
			if weighted {
				weight = math.Float32frombits(u32(params[12:]))
			}

			if volume > 0 && weight > 0 {
				variants = append(variants, Variant{strings.TrimPrefix(string(path), `\`), float64(min(volume, 1)), float64(weight)})
			}
		}

		if len(variants) > 0 {
			bank[key] = variants
		}
	}

	return bank, nil
}

// Pick selects a weighted variant using a uniform draw in [0,1).
func (b Bank) Pick(key Key, draw float64) (Variant, bool) {
	variants := b[key]

	var total float64
	for _, v := range variants {
		total += v.Weight
	}

	draw *= total
	for _, v := range variants {
		draw -= v.Weight
		if draw < 0 {
			return v, true
		}
	}

	return Variant{}, false
}
