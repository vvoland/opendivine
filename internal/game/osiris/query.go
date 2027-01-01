// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"math"

	"grono.dev/opendivine/pkg/assets/story"
)

// Compute a query row before binding it like a fact. An output may have
// its own constant constraint or refer to a slot already bound on the left.
func (r *Runtime) queryRows(n *story.Node, a story.Adaptor, slots []story.Value) ([][]story.Value, bool) {
	for _, f := range r.functions[n.Name] {
		sig := f.Signature
		if f.Type != story.FunctionQuery || f.ID != n.ID || len(sig.ParameterTypes) != len(a.Projection) {
			continue
		}

		row := make([]story.Value, len(a.Projection))
		for _, c := range a.Constants {
			if int(c.Column) >= len(row) {
				return nil, false
			}

			row[c.Column] = c.Value
		}

		for i, col := range a.Projection {
			if i/8 >= len(sig.OutputMask) {
				return nil, false
			}

			if sig.OutputMask[i/8]&(0x80>>(i%8)) != 0 {
				row[i] = story.Value{Type: sig.ParameterTypes[i]}
				continue
			}

			if col != 0xff && int(col) < len(slots) {
				row[i] = slots[col]
			}
		}

		if !accepts(sig.ParameterTypes, row) {
			return nil, false
		}

		switch n.Name {
		case "IntegerMin", "RealMin":
			if len(row) != 4 || row[0].Text != "FUNCTION_Math" {
				return nil, false
			}

			if n.Name == "IntegerMin" {
				row[3].Bits = uint32(min(int32(row[1].Bits), int32(row[2].Bits)))
			} else {
				row[3].Bits = math.Float32bits(min(math.Float32frombits(row[1].Bits), math.Float32frombits(row[2].Bits)))
			}
		default:
			if r.Query == nil || !r.Query(n.Name, row) {
				return nil, false
			}
		}

		return [][]story.Value{row}, true
	}

	return nil, false
}
