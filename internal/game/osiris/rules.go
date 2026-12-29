// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"slices"

	"grono.dev/opendivine/pkg/assets/story"
)

// Adaptors project tuple columns onto rule-local slots. A column with no
// slot can still have a constant constraint. Shared slots are join keys.
func bind(a story.Adaptor, row, base []story.Value) ([]story.Value, bool) {
	if len(row) != len(a.Projection) {
		return nil, false
	}

	for _, c := range a.Constants {
		if int(c.Column) >= len(row) || c.Value.Null || row[c.Column] != c.Value {
			return nil, false
		}
	}

	slots := slices.Clone(base)

	for i, col := range a.Projection {
		if col == 0xff {
			continue
		}

		if int(col) >= len(slots) {
			slots = append(slots, make([]story.Value, int(col)+1-len(slots))...)
		}

		if slots[col].Type != 0 && slots[col] != row[i] {
			return nil, false
		}

		slots[col] = row[i]
	}

	return slots, true
}

// Intermediate nodes pass a dense tuple in slot order. Rule arguments
// instead address the original slots, which can have gaps.
func compact(slots []story.Value) []story.Value {
	return slices.DeleteFunc(slots, func(v story.Value) bool { return v.Type == 0 })
}

func matches(c *story.Comparison, slots []story.Value) bool {
	values := c.Operands
	for i, col := range c.Columns {
		if col != 0xff {
			if int(col) >= len(slots) {
				return false
			}

			values[i] = slots[col]
		}
	}

	a, b := values[0], values[1]
	if a.Type == 0 || a.Type != b.Type || a.Null || b.Null {
		return false
	}

	switch c.Operator {
	case 4:
		return a == b
	case 5:
		return a != b
	}

	return false
}

// Follow the transient input through the graph. Only stored relations may
// supply the right side: an unsupported query is not evidence of absence.
func (r *Runtime) forward(parent *story.Node, row []story.Value, depth int) {
	if depth > 64 {
		return
	}

	net := r.story.Network
	for _, e := range parent.Edges {
		if !r.Active[e.Goal] || e.Side == 2 {
			continue
		}

		n := &net.Nodes[e.Target-1]

		left, ok := bind(net.Adaptors[n.Inputs[0].Adaptor-1], row, nil)
		if !ok {
			continue
		}

		switch n.Kind {
		case story.NodeRule:
			r.run(n.Rule.Actions, left, depth)
		case story.NodeComparison:
			if matches(n.Comparison, left) {
				r.forward(n, compact(left), depth+1)
			}
		case story.NodeAnd, story.NodeNotAnd:
			right := n.Inputs[1]

			rows, known := r.rows(&net.Nodes[right.Parent-1])
			if !known {
				continue
			}

			found := false

			for _, fact := range rows {
				joined, ok := bind(net.Adaptors[right.Adaptor-1], fact, left)
				if !ok {
					continue
				}

				found = true

				if n.Kind == story.NodeNotAnd {
					break
				}

				r.forward(n, compact(joined), depth+1)
			}

			if !found && n.Kind == story.NodeNotAnd {
				r.forward(n, compact(left), depth+1)
			}
		}
	}
}
