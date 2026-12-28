// SPDX-License-Identifier: GPL-3.0-only

package dialogue

import (
	"cmp"
	"slices"
)

const (
	removeReply = 1
	offerReply  = 2
	answer      = 3
	enable      = 5
	disable     = 6
)

// Session holds dialogue-local state across conversations in one game.
type Session struct {
	EventChanged     func(uint32, bool)
	OnClose          func()
	OnVoice          func(string) // empty for an unvoiced answer or end of dialogue
	nodes            map[uint32]*node
	roots            map[uint32][]*node
	flags            map[uint32]bool
	current          *node
	offered, visible []*node
}

func (s *Session) eligible(n *node) bool {
	if !n.enabled || (n.once && n.used) {
		return false
	}

	for _, id := range n.require {
		if !s.flags[id] {
			return false
		}
	}

	for _, id := range n.exclude {
		if s.flags[id] {
			return false
		}
	}

	return true
}

func (s *Session) best(options []*node) *node {
	var best *node
	for _, n := range options {
		if s.eligible(n) && (best == nil || n.priority > best.priority) {
			best = n
		}
	}

	return best
}

// Start selects the highest-priority eligible greeting, in file order on ties.
func (s *Session) Start(group uint32) bool {
	root := s.best(s.roots[group])
	if root == nil {
		return false
	}

	s.Close()
	s.show(root)

	return true
}

func (s *Session) Close() {
	active := s.Active()
	s.current = nil
	s.offered = nil

	s.visible = nil
	if active && s.OnVoice != nil {
		s.OnVoice("")
	}

	if active && s.OnClose != nil {
		s.OnClose()
	}
}

func (s *Session) Active() bool { return s != nil && s.current != nil }

func (s *Session) Answer() Line { return s.current.line }

func (s *Session) ReplyCount() int { return len(s.visible) }

// Event reports a dialogue condition, including values restored from a save.
func (s *Session) Event(id uint32) bool { return s.flags[id] }

func (s *Session) Reply(i int) Line { return s.visible[i].line }

// Choose advances through a player reply and its eligible NPC answer.
func (s *Session) Choose(i int) {
	if i < 0 || i >= len(s.visible) {
		return
	}

	n := s.visible[i]
	s.apply(n)

	var answers []*node

	for _, l := range n.links {
		if l.kind == answer {
			answers = append(answers, s.nodes[l.target])
		}
	}

	next := s.best(answers)
	if next == nil {
		s.Close()
		return
	}

	s.show(next)
}

func (s *Session) show(n *node) {
	s.current = n
	s.apply(n)

	if s.OnVoice != nil {
		s.OnVoice(n.line.Voice)
	}

	s.visible = s.visible[:0]
	for _, option := range s.offered {
		if s.eligible(option) {
			s.visible = append(s.visible, option)
		}
	}

	slices.SortStableFunc(s.visible, func(a, b *node) int { return cmp.Compare(a.order, b.order) })
}

// SetEvent updates a condition from the world without echoing it as a
// dialogue action. It takes effect on the next turn.
func (s *Session) SetEvent(id uint32, value bool) {
	s.flags[id] = value
}

func (s *Session) setFlag(id uint32, value bool) {
	if s.flags[id] == value {
		return
	}

	s.flags[id] = value
	if s.EventChanged != nil {
		s.EventChanged(id, value)
	}
}

func (s *Session) apply(n *node) {
	n.used = true
	for _, id := range n.set {
		s.setFlag(id, true)
	}

	for _, id := range n.clear {
		s.setFlag(id, false)
	}

	// A farewell clears earlier topics, but it can still lead to an
	// answer with new questions. Other turns retain unasked topics.
	if n.end {
		s.offered = nil
	} else {
		s.remove(n)
	}

	for _, l := range n.links {
		target := s.nodes[l.target]
		switch l.kind {
		case removeReply:
			s.remove(target)
		case offerReply:
			if !slices.Contains(s.offered, target) {
				s.offered = append(s.offered, target)
			}
		case enable, disable:
			target.enabled = l.kind == enable
		}
	}
}

func (s *Session) remove(n *node) {
	if i := slices.Index(s.offered, n); i >= 0 {
		s.offered = slices.Delete(s.offered, i, i+1)
	}
}
