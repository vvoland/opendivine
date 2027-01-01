// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"math"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestQueryBindings(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name                      string
		kind, first, second, want uint32
	}{
		{"IntegerMin", 1, 42, 0xffffffff, 0xffffffff},
		{"RealMin", 2, math.Float32bits(2.5), math.Float32bits(0.75), math.Float32bits(0.75)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := story.Function{ID: 1, Name: tc.name, Type: story.FunctionQuery, Signature: story.Signature{OutputMask: []byte{0x10}, ParameterTypes: []uint32{13, tc.kind, tc.kind, tc.kind}}}
			r := NewRuntime(&story.Story{Network: &story.Network{Tables: &story.Tables{Functions: []story.Function{f}}}})
			n := story.Node{ID: 1, Kind: story.NodeDivQuery, Name: tc.name, Arity: 4}
			left := []story.Value{{Type: tc.kind, Bits: tc.first}}
			a := story.Adaptor{Projection: []byte{0xff, 0, 0xff, 1}, Constants: []story.Constant{{Column: 0, Value: story.Value{Type: 13, Text: "FUNCTION_Math"}}, {Column: 2, Value: story.Value{Type: tc.kind, Bits: tc.second}}}}
			rows, known := r.queryRows(&n, a, left)
			assert.Assert(t, known)
			assert.Equal(t, len(rows), 1)
			slots, match := bind(a, rows[0], left)
			assert.Assert(t, match)
			assert.Equal(t, slots[1], story.Value{Type: tc.kind, Bits: tc.want})
			// The same output column can constrain the query instead of assigning a variable.
			a.Projection[3] = 0xff
			a.Constants = append(a.Constants, story.Constant{Column: 3, Value: story.Value{Type: tc.kind, Bits: tc.first}})
			rows, known = r.queryRows(&n, a, left)
			assert.Assert(t, known)

			_, match = bind(a, rows[0], left)
			assert.Assert(t, !match)

			_, known = r.queryRows(&n, a, nil)
			assert.Assert(t, !known)
		})
	}
}
