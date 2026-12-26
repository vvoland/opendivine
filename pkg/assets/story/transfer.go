// SPDX-License-Identifier: GPL-3.0-only

package story

// transfersQuestItems checks the installed hand-in rule. The same event
// may also be cleared by a possession refresh, outside DialogEventCleared.
func (s *Story) transfersQuestItems() bool {
	net := s.Network
	for _, n := range net.Nodes {
		if n.Rule == nil || len(n.Inputs) != 1 {
			continue
		}

		owned := net.Nodes[n.Inputs[0].Parent-1]
		if owned.Kind != NodeAnd || len(owned.Inputs) != 2 || net.Nodes[owned.Inputs[1].Parent-1].Name != "NpcHasObjectTypeGroup" {
			continue
		}

		match := net.Nodes[owned.Inputs[0].Parent-1]
		if match.Kind != NodeAnd || len(match.Inputs) != 2 || net.Nodes[match.Inputs[0].Parent-1].Name != "DialogEventCleared" || net.Nodes[match.Inputs[1].Parent-1].Name != "ObjectClassesQuest" {
			continue
		}
		// The event's condition and partner must join the quest's event
		// and the group actually held by the hero.
		cleared := net.Adaptors[match.Inputs[0].Adaptor-1]
		quest := net.Adaptors[match.Inputs[1].Adaptor-1]

		held := net.Adaptors[owned.Inputs[1].Adaptor-1]
		if len(cleared.Projection) != 4 || len(quest.Projection) != 3 || len(held.Projection) != 2 || len(held.Constants) != 1 {
			continue
		}

		owner := held.Constants[0]
		if owner.Column != 0 || owner.Value.Text != "NPC_Hero" || cleared.Projection[1] != quest.Projection[1] || quest.Projection[0] != held.Projection[1] {
			continue
		}

		for _, action := range n.Rule.Actions {
			args := action.Arguments
			if action.Name != "TransferOneOfObjectTypeGroup" || action.Negate || len(args) != 3 {
				continue
			}

			if !args[0].Variable && args[0].Value.Text == owner.Value.Text && args[1].Variable && args[1].Slot == cleared.Projection[3] && args[2].Variable && args[2].Slot == quest.Projection[0] {
				return true
			}
		}
	}

	return false
}
