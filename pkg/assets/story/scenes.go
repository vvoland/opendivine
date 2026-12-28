// SPDX-License-Identifier: GPL-3.0-only

package story

import "strings"

type ExitScene struct {
	ID, Goal      uint32
	From, Through string
	NPC, Frame    string
	HideShroud    bool
}

// Only bind fully literal inputs. An unbound column or a remapping would
// require evaluating the join with a tuple at runtime.
func (net *Network) literals(p Input, kind NodeKind, name string, types ...SymbolType) ([]Value, bool) {
	parent := net.Nodes[p.Parent-1]

	a := net.Adaptors[p.Adaptor-1]
	if parent.Kind != kind || parent.Name != name || len(a.Remap) != 0 || len(a.Projection) != len(types) || len(a.Constants) != len(types) {
		return nil, false
	}

	values := make([]Value, len(types))

	for _, c := range a.Constants {
		i := int(c.Column)
		if i >= len(types) || a.Projection[i] != 0xff || values[i].Type != 0 || c.Value.Null || c.Value.Type != uint32(types[i]) {
			return nil, false
		}

		values[i] = c.Value
	}

	return values, true
}

func (a Action) call(name string, types ...SymbolType) bool {
	if a.Name != name || a.Negate || len(a.Arguments) != len(types) {
		return false
	}

	for i, arg := range a.Arguments {
		if arg.Variable || arg.Value.Null || arg.Value.Type != uint32(types[i]) {
			return false
		}
	}

	return true
}

// Join the launch and camera rules by goal and scene ID, independent of
// serialization order. Only independent startup goals can launch here.
func (s *Story) exitScenes() []ExitScene {
	net := s.Network

	type key struct{ goal, id uint32 }

	starts := make(map[key][]Action)

	for _, root := range net.Nodes {
		if root.Name != "DoStartScene" {
			continue
		}

		for _, edge := range root.Edges {
			n := net.Nodes[edge.Target-1]
			if n.Rule == nil {
				continue
			}

			if args, ok := net.literals(n.Inputs[0], NodeEvent, root.Name, 1); ok {
				starts[key{edge.Goal, args[0].Bits}] = n.Rule.Actions
			}
		}
	}

	var scenes []ExitScene

	for _, join := range net.Nodes {
		if join.Kind != NodeAnd {
			continue
		}

		left, ok := net.literals(join.Inputs[0], NodeEvent, "NpcLeavesRegion", SymbolNPC, SymbolRegion)
		if !ok || left[0].Text != "NPC_Hero" {
			continue
		}

		right, ok := net.literals(join.Inputs[1], NodeFact, "InRegion", SymbolNPC, SymbolRegion)
		if !ok || right[0] != left[0] {
			continue
		}

		for _, edge := range join.Edges {
			n := net.Nodes[edge.Target-1]
			if n.Rule == nil || len(n.Rule.Actions) != 1 || !n.Rule.Actions[0].call("StartScene", 1) || edge.Goal == 0 || int(edge.Goal) > len(s.Goals) {
				continue
			}

			goal := s.Goals[edge.Goal-1]
			if len(goal.Parents) != 0 || goal.State != 0 || goal.Flags != 0 {
				continue
			}

			if _, ok := net.literals(n.Inputs[0], NodeAnd, ""); !ok {
				continue
			}

			id := n.Rule.Actions[0].Arguments[0].Value.Bits

			actions := starts[key{edge.Goal, id}]
			if !cameraScene(actions, edge.Goal) {
				continue
			}

			frame := actions[3].Arguments
			scenes = append(scenes, ExitScene{ID: id, Goal: edge.Goal, From: strings.TrimPrefix(left[1].Text, "REGION_"), Through: strings.TrimPrefix(right[1].Text, "REGION_"), NPC: strings.TrimPrefix(frame[0].Value.Text, "NPC_"), Frame: frame[1].Value.Text, HideShroud: hidesShroud(actions)})
		}
	}

	return scenes
}

func hidesShroud(actions []Action) bool {
	hidden := false

	for _, a := range actions {
		if a.call("SetRenderShroud", SymbolEngine, 1) && a.Arguments[0].Value.Text == "ENGINE_GAME" {
			hidden = a.Arguments[1].Value.Bits == 0
		}
	}

	return hidden
}

// This cutaway can lock input and follow a single actor. Reject other
// camera modes, targets or additional effects rather than skipping them.
func cameraScene(a []Action, goal uint32) bool {
	if len(a) != 6 {
		return false
	}

	for i, name := range []string{"SetRenderShroud", "InterfaceDisabled", "SetLineOfSightClipping"} {
		if !a[i].call(name, SymbolEngine, 1) || a[i].Arguments[0].Value.Text != "ENGINE_GAME" || (i != 0 && a[i].Arguments[1].Value.Bits != []uint32{0, 1, 0}[i]) {
			return false
		}
	}

	return a[3].call("StartScriptFrame", SymbolNPC, 3) && a[4].call("ShiftToNpc", SymbolNPC, 1) && a[4].Arguments[0].Value == a[3].Arguments[0].Value && a[4].Arguments[1].Value.Bits == 1 && a[5].call("") && a[5].Goal == int32(goal)
}
