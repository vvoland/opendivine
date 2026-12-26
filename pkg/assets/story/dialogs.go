// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"bytes"
	"fmt"
	"strings"
)

type DialogBindings struct {
	Defaults map[string]uint32 // NPC name to conversation group
	Story    *Story
}

// Select facts by relation name and type, not a byte signature that may
// occur in another function or in the middle of a serialized record.
func (s *Story) facts(name string, types ...SymbolType) ([][]Symbol, error) {
	symbols := make(map[string]Symbol)
	for _, sym := range s.Network.Tables.Symbols {
		symbols[sym.Name] = sym
	}

	for _, n := range s.Network.Nodes {
		if n.Kind != NodeFact || n.Name != name || n.Database == 0 || int(n.Database) > len(s.Databases) {
			continue
		}

		rows := s.Databases[n.Database-1].Rows

		result := make([][]Symbol, len(rows))
		for i, row := range rows {
			if len(row) != len(types) {
				return nil, fmt.Errorf("story: invalid %s arity", name)
			}

			result[i] = make([]Symbol, len(types))
			for j, value := range row {
				typ := types[j]
				if value.Null || value.Type != uint32(typ) {
					return nil, fmt.Errorf("story: invalid %s row %d column %d", name, i, j)
				}

				if typ == 1 {
					result[i][j] = Symbol{Type: typ, ID: value.Bits}
					continue
				}

				sym, ok := symbols[value.Text]
				if !ok || sym.Type != typ {
					return nil, fmt.Errorf("story: unknown %s symbol %q", name, value.Text)
				}

				result[i][j] = sym
			}
		}

		return result, nil
	}

	return nil, fmt.Errorf("story: missing relation %s", name)
}

func DefaultDialogs(data []byte) (*DialogBindings, error) {
	s, err := Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	rows, err := s.facts("DefaultDialog", SymbolNPC, SymbolDialog, 1)
	if err != nil {
		return nil, err
	}

	b := &DialogBindings{Story: s, Defaults: make(map[string]uint32)}

	for _, row := range rows {
		name := strings.TrimPrefix(row[0].Name, "NPC_")
		if _, ok := b.Defaults[name]; ok {
			return nil, fmt.Errorf("story: duplicate default dialogue for %q", name)
		}

		b.Defaults[name] = row[1].ID
	}

	return b, nil
}
