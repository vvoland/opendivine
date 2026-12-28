// SPDX-License-Identifier: GPL-3.0-only

package story

import "strings"

type SpeechRules struct {
	AfterFrame map[[2]string]string
	Actions    map[string][]SpeechAction
	Sight      []SightRule
}

type SpeechAction struct {
	NPC, Frame   string
	Event, Delay uint32
	Enabled      bool
	Caster       string
	Spell, Level uint32
}

type SightRule struct {
	Seen, Focus, Message string
	Unless               uint32
	HideShroud           bool
}

// A literal event is identified by its goal as well as its arguments.
// A matching label from an unrelated quest must not start a scene.
type eventKey struct {
	goal  uint32
	name  string
	value Value
}

func (s *Story) speechRules(scenes []ExitScene) SpeechRules {
	out := SpeechRules{AfterFrame: make(map[[2]string]string), Actions: make(map[string][]SpeechAction)}
	symbols := make(map[string]uint32)

	for _, sym := range s.Network.Tables.Symbols {
		if sym.Type == SymbolDialogEvent {
			symbols[sym.Name] = sym.ID
		}
	}

	net := s.Network
	events := make(map[eventKey][]Action)

	for _, root := range net.Nodes {
		if root.Kind != NodeEvent {
			continue
		}

		for _, edge := range root.Edges {
			n := net.Nodes[edge.Target-1]
			if n.Rule == nil || edge.Goal == 0 || int(edge.Goal) > len(s.Goals) {
				continue
			}

			p := n.Inputs[0]
			a := n.Rule.Actions

			switch root.Name {
			case "NpcScriptFrameFinished":
				v, ok := net.literals(p, NodeEvent, root.Name, SymbolNPC, 3)
				if !ok || len(a) != 1 || !a[0].call("StartMonologue", SymbolEngine, 3) {
					continue
				}

				for _, scene := range scenes {
					if s.childOf(edge.Goal, scene.Goal) && v[0].Text == "NPC_"+scene.NPC && v[1].Text == scene.Frame {
						out.AfterFrame[[2]string{scene.NPC, scene.Frame}] = a[0].Arguments[1].Value.Text
					}
				}
			case "MonologueEvent", "TimerFinished":
				if v, ok := net.literals(p, NodeEvent, root.Name, SymbolEngine, 3); ok && v[0].Text == "ENGINE_GAME" {
					events[eventKey{edge.Goal, root.Name, v[1]}] = a
				}
			case "MoveCameraToNpcFinished":
				if v, ok := net.literals(p, NodeEvent, root.Name, 3); ok {
					events[eventKey{edge.Goal, root.Name, v[0]}] = a
				}
			default:
				if v, ok := net.literals(p, NodeEvent, root.Name, 1); ok {
					events[eventKey{edge.Goal, root.Name, v[0]}] = a
				}
			}
		}
	}

	for key, actions := range events {
		if key.name != "MonologueEvent" {
			continue
		}

		for _, scene := range scenes {
			if s.childOf(key.goal, scene.Goal) || s.grandchildOf(key.goal, scene.Goal) {
				out.Actions[key.value.Text] = lineActions(key.goal, actions, events, symbols)
			}
		}
	}

	for _, join := range net.Nodes {
		if join.Kind != NodeNotAnd {
			continue
		}

		for _, e := range join.Edges {
			for _, scene := range scenes {
				if s.grandchildOf(e.Goal, scene.Goal) {
					if rule, ok := net.sightRule(join, e, events, symbols); ok {
						out.Sight = append(out.Sight, rule)
					}
				}
			}
		}
	}

	return out
}

func (s *Story) childOf(id, parent uint32) bool {
	if id == 0 || int(id) > len(s.Goals) {
		return false
	}

	p := s.Goals[id-1].Parents

	return len(p) == 1 && p[0] == parent
}
func (s *Story) grandchildOf(id, parent uint32) bool {
	if id == 0 || int(id) > len(s.Goals) {
		return false
	}

	p := s.Goals[id-1].Parents

	return len(p) == 1 && s.childOf(p[0], parent)
}

func lineActions(goal uint32, actions []Action, events map[eventKey][]Action, symbols map[string]uint32) []SpeechAction {
	var out []SpeechAction

	for _, a := range actions {
		v := a.Arguments
		switch {
		case a.call("StartScriptFrame", SymbolNPC, 3):
			out = append(out, SpeechAction{NPC: strings.TrimPrefix(v[0].Value.Text, "NPC_"), Frame: v[1].Value.Text})
		case a.call("CastSpellOn", SymbolNPC, 1, SymbolNPC, 1):
			out = append(out, SpeechAction{Caster: strings.TrimPrefix(v[0].Value.Text, "NPC_"), Spell: v[1].Value.Bits, NPC: strings.TrimPrefix(v[2].Value.Text, "NPC_"), Level: v[3].Value.Bits})
		case a.call("SetAndRememberDialogEvent", SymbolDialogEvent, 1) && v[1].Value.Bits <= 1:
			if id, ok := symbols[v[0].Value.Text]; ok {
				out = append(out, SpeechAction{Event: id, Enabled: v[1].Value.Bits == 1})
			}
		case a.call("LaunchTimer", SymbolEngine, 3, 1) && v[0].Value.Text == "ENGINE_GAME":
			for _, end := range events[eventKey{goal, "TimerFinished", v[1].Value}] {
				if end.call("ShiftToNpc", SymbolNPC, 1) && end.Arguments[0].Value.Text == "NPC_Hero" {
					out = append(out, SpeechAction{Delay: v[2].Value.Bits})
				}
			}
		}
	}

	return out
}

// Sees AND NOT DialogConditionTrue AND NOT Triggered. Resolve the
// procedure, scene ID and camera completion label through their adaptors.
func (net *Network) sightRule(join Node, edge Edge, events map[eventKey][]Action, symbols map[string]uint32) (SightRule, bool) {
	var r SightRule

	n := net.Nodes[edge.Target-1]
	if n.Rule == nil || len(n.Rule.Actions) != 2 {
		return r, false
	}

	prev := net.Nodes[join.Inputs[0].Parent-1]
	if prev.Kind != NodeNotAnd {
		return r, false
	}

	pair, ok := net.literals(prev.Inputs[0], NodeFact, "Sees", SymbolNPC, SymbolNPC)
	if !ok || pair[0].Text != "NPC_Hero" {
		return r, false
	}

	cond, ok := net.literals(prev.Inputs[1], NodeFact, "DialogConditionTrue", SymbolDialogEvent)
	if !ok {
		return r, false
	}

	r.Unless, ok = symbols[cond[0].Text]
	if !ok {
		return r, false
	}

	guard, ok := net.literals(join.Inputs[1], NodeFact, "Triggered", 3)

	mark, proc := n.Rule.Actions[0], n.Rule.Actions[1]
	if !ok || !mark.call("Triggered", 3) || mark.Arguments[0].Value != guard[0] || !proc.call(proc.Name, 1) {
		return r, false
	}

	launch := events[eventKey{edge.Goal, proc.Name, proc.Arguments[0].Value}]
	if len(launch) != 1 || !launch[0].call("StartScene", 1) {
		return r, false
	}

	start := events[eventKey{edge.Goal, "DoStartScene", launch[0].Arguments[0].Value}]

	r.HideShroud = hidesShroud(start)
	for _, cam := range start {
		if !cam.call("MoveCameraToNpc", SymbolNPC, 3, 1) {
			continue
		}

		for _, a := range events[eventKey{edge.Goal, "MoveCameraToNpcFinished", cam.Arguments[1].Value}] {
			if a.call("StartMonologue", SymbolEngine, 3) {
				r.Seen = strings.TrimPrefix(pair[1].Text, "NPC_")
				r.Focus = strings.TrimPrefix(cam.Arguments[0].Value.Text, "NPC_")
				r.Message = a.Arguments[1].Value.Text

				return r, true
			}
		}
	}

	return r, false
}
