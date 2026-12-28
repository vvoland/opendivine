// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"encoding/binary"
	"fmt"
)

// Speech links localized text to its owner and optional story callback.
type Speech struct {
	Owner       int
	Duration    uint32
	Voice       uint32
	Text, Event string
}

// ReadSpeech reads a named block from the localized Divinity Monologues V1.0
// stream. Names and event IDs live in the startup registries, not mono.cmp.
func ReadSpeech(startup, data []byte, name string) ([]Speech, error) {
	names, err := nameTable(startup, "Monologues")
	if err != nil {
		return nil, err
	}

	events, err := nameTable(startup, "MonologueEvents")
	if err != nil {
		return nil, err
	}

	id, ok := names[name]

	r := startupReader{data: data}
	if !ok || r.text() != "Divinity Monologues V1.0" || r.word() != uint32(len(names)) {
		return nil, fmt.Errorf("invalid monologue %q", name)
	}

	var lines []Speech

	u32 := binary.LittleEndian.Uint32

	for block := 0; block <= id; block++ {
		count := r.word()
		r.take(8)

		if count > uint32(len(r.data)/80) {
			return nil, fmt.Errorf("invalid monologue count %d", count)
		}

		for range count {
			body := r.take(52)
			if body == nil {
				return nil, r.err
			}

			r.take(4)
			voice := r.word() // +0x38, used by div.exe 0x4fbb25 and 0x4fbdf7
			r.take(4 * uint64(u32(body[48:])))
			text := r.text()
			r.take(12)
			r.text() // portrait

			if r.err != nil {
				return nil, r.err
			}

			if block != id {
				continue
			}

			line := Speech{Owner: int(u32(body[28:])), Duration: u32(body[20:]), Voice: voice, Text: text}
			for label, index := range events {
				if uint32(index) == u32(body[36:]) {
					line.Event = label
					break
				}
			}

			lines = append(lines, line)
		}
	}

	return lines, nil
}
