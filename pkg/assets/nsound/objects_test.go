// SPDX-License-Identifier: GPL-3.0-only

package nsound

import (
	"encoding/binary"
	"io"
	"math"
	"testing"

	"gotest.tools/v3/assert"
)

func TestObjectAndActorShareID(t *testing.T) {
	t.Parallel()

	var data []byte

	for domain, name := range []string{`\item.wav`, `\voice.wav`} {
		var header [64]byte

		header[0], header[4], header[12] = byte(domain), 7, 5
		binary.LittleEndian.PutUint32(header[24:], math.Float32bits(0.5))
		header[44], header[60] = 1, 1
		data = append(data, header[:]...)
		data = binary.LittleEndian.AppendUint32(data, uint32(len(name)))
		data = append(data, name...)
		data = binary.LittleEndian.AppendUint64(data, 0)
		data = binary.LittleEndian.AppendUint32(data, math.Float32bits(0.75))
	}

	bank, err := Decode(data)
	assert.NilError(t, err)

	v, ok := bank.Pick(Key{Object: 7, Event: Move}, 0.9)
	assert.Assert(t, ok)
	assert.Equal(t, v, Variant{Path: "item.wav", Volume: 0.375, Weight: 1})

	_, err = Decode(data[:len(data)-1])
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}
