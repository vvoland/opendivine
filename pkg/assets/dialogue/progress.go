// SPDX-License-Identifier: GPL-3.0-only

package dialogue

import (
	"errors"
	"maps"
	"slices"
)

// Progress holds mutable dialogue state between conversations.
// IDs refer to graph nodes, not localized text indices.
type Progress struct {
	Flags          map[uint32]bool
	Used, Disabled []uint32
	NodeCount      int
}

func (s *Session) Progress() Progress {
	p := Progress{Flags: maps.Clone(s.flags), NodeCount: len(s.nodes)}
	for id, n := range s.nodes {
		if n.used {
			p.Used = append(p.Used, id)
		}

		if !n.enabled {
			p.Disabled = append(p.Disabled, id)
		}
	}

	slices.Sort(p.Used)
	slices.Sort(p.Disabled)

	return p
}

// RestoreProgress restores a snapshot without replaying dialogue events.
func (s *Session) RestoreProgress(p Progress) error {
	if p.Flags == nil || p.NodeCount != len(s.nodes) {
		return errors.New("dialogue: incompatible progress")
	}

	for _, ids := range [][]uint32{p.Used, p.Disabled} {
		for _, id := range ids {
			if s.nodes[id] == nil {
				return errors.New("dialogue: unknown saved node")
			}
		}
	}

	s.Close()

	s.flags = maps.Clone(p.Flags)
	for _, n := range s.nodes {
		n.used, n.enabled = false, true
	}

	for _, id := range p.Used {
		s.nodes[id].used = true
	}

	for _, id := range p.Disabled {
		s.nodes[id].enabled = false
	}

	return nil
}
