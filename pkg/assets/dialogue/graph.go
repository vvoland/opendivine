// SPDX-License-Identifier: GPL-3.0-only

package dialogue

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Line identifies a localized line, including index zero, which is valid.
type Line struct {
	Index uint32
	Text  string
	Voice string
}

type node struct {
	line                         Line
	root, used, enabled          bool
	require, exclude, set, clear []uint32
	end, once                    bool
	priority, order              uint32
	links                        []link
}

type link struct {
	kind, target uint32
}

type decoder struct {
	data []byte
	err  error
}

func (d *decoder) take(n uint32) []byte {
	if d.err != nil || uint64(n) > uint64(len(d.data)) {
		d.err = io.ErrUnexpectedEOF
		return nil
	}

	v := d.data[:n]
	d.data = d.data[n:]

	return v
}

func (d *decoder) word() uint32 {
	if v := d.take(4); v != nil {
		return binary.LittleEndian.Uint32(v)
	}

	return 0
}

func (d *decoder) events() []uint32 {
	count := d.word()
	if uint64(count)*4 > uint64(len(d.data)) {
		d.err = io.ErrUnexpectedEOF
		return nil
	}

	ids := make([]uint32, count)
	for i := range ids {
		ids[i] = d.word()
	}

	return ids
}

// Decode loads dialogs.div, dialogs.000 and the lines from DecodeText.
// The graph contains variable-size nodes; the startup file only overrides
// event values and three bytes of state per node, keyed by ID, not text index.
func Decode(graph, state []byte, lines []string) (*Session, error) {
	d := decoder{data: graph}
	if d.word() != 1 || d.word() != 6 || d.word() != 11 {
		return nil, errors.New("dialogue: invalid graph header")
	}

	s := &Session{nodes: make(map[uint32]*node), roots: make(map[uint32][]*node), flags: make(map[uint32]bool)}

	for range d.word() {
		group, count := d.word(), d.word()
		if d.err != nil || group > 0xffff {
			return nil, errors.New("dialogue: invalid group header")
		}

		for range count {
			id, index := d.word(), d.word()
			if d.err != nil || id>>16 != group || s.nodes[id] != nil || uint64(index) >= uint64(len(lines)) {
				return nil, fmt.Errorf("dialogue: invalid node %#x, text %d", id, index)
			}

			n := &node{line: Line{Index: index, Text: lines[index]}, root: d.word() != 0}
			n.line.Voice = string(d.take(d.word()))
			d.take(8) // reserved
			n.require, n.exclude = d.events(), d.events()
			n.set, n.clear = d.events(), d.events()
			n.end, n.once = d.word() != 0, d.word() != 0
			n.priority, n.order = d.word(), d.word()

			n.enabled = d.word() != 0
			for range d.word() {
				l := link{kind: d.word(), target: d.word()}
				switch l.kind {
				case removeReply, offerReply, answer, enable, disable:
					n.links = append(n.links, l)
				default:
					return nil, fmt.Errorf("dialogue: invalid link type %d at %#x", l.kind, id)
				}
			}

			if d.err != nil {
				return nil, fmt.Errorf("dialogue: node %#x: %w", id, d.err)
			}

			s.nodes[id] = n
			if n.root {
				s.roots[group] = append(s.roots[group], n)
			}
		}
	}

	if len(d.data) != 0 {
		return nil, errors.New("dialogue: trailing graph data")
	}

	for id, n := range s.nodes {
		for _, l := range n.links {
			if s.nodes[l.target] == nil || id>>16 != l.target>>16 {
				return nil, fmt.Errorf("dialogue: invalid link %#x to %#x", id, l.target)
			}
		}
	}

	if err := s.restore(state); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Session) restore(state []byte) error {
	d := decoder{data: state}
	if d.word() != 1 {
		return errors.New("dialogue: invalid state header")
	}

	for range d.word() {
		id, value := d.word(), d.take(1)
		if d.err != nil {
			return d.err
		}

		s.flags[id] = value[0] != 0
	}

	count := d.word()
	if d.err != nil || int(count) != len(s.nodes) || uint64(count)*7 != uint64(len(d.data)) {
		return errors.New("dialogue: invalid state size")
	}

	seen := make(map[uint32]bool)

	for range count {
		id, values := d.word(), d.take(3)

		n := s.nodes[id]
		if n == nil || seen[id] || n.root != (values[0] != 0) {
			return fmt.Errorf("dialogue: invalid state for node %#x", id)
		}

		seen[id] = true
		n.used, n.enabled = values[1] != 0, values[2] != 0
	}

	return nil
}
