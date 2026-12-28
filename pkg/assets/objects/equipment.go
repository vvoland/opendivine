// SPDX-License-Identifier: GPL-3.0-only

package objects

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"grono.dev/opendivine/pkg/assets/soundcmp"
)

// Equipment describes a base item, before any generated modifiers.
type Equipment struct {
	Slot                      string
	Handle                    uint16 // localized name in text.cmp group 14
	Durability, MaxDurability int
	WeaponType                string
	Backstab                  bool
	Image                     uint16 // framed equipment art in imagelist 5
	Strength, Dexterity       int
	Hands                     byte
	ArmorClass                int
	Dice, Sides, Add          int
}

// ReadEquipment resolves catalogue indices through the item registry in global.cmp.
func (c *Catalog) ReadEquipment(r io.ReaderAt) (map[int]Equipment, error) {
	a, err := soundcmp.Open(r)
	if err != nil {
		return nil, err
	}

	links, err := a.Read("itemstat/itemlink.dat")
	if err != nil {
		return nil, err
	}

	stats, err := a.Read("itemstat/itemstat.txt")
	if err != nil {
		return nil, err
	}

	byName, err := parseEquipment(string(stats))
	if err != nil {
		return nil, err
	}

	// Charm handles occupy a separate namespace and overlap item handles.
	byHandle := make(map[uint16]Equipment)

	for line := range strings.Lines(string(links)) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "set link item ") {
			continue
		}

		var (
			name   string
			handle uint16
		)
		if _, err := fmt.Sscanf(line, "set link item %q handle %d", &name, &handle); err != nil {
			return nil, fmt.Errorf("item link %q: %w", line, err)
		}

		eq, ok := byName[strings.ToLower(name)]
		if !ok {
			return nil, fmt.Errorf("missing item definition %q", name)
		}

		byHandle[handle] = eq
	}

	items := make(map[int]Equipment)

	for i, obj := range c.Entries {
		if !obj.HasS(SItemClass) {
			continue
		}

		// Only the two packed value layouts seen on shipped equipment.
		// The function parameter and function precede the item in the second.
		var off int

		// Only value-bearing flags up to and including SItemClass affect its offset.
		const valueFlags = 0x35d7f | SItemClass
		switch obj.FlagsA & valueFlags {
		case SItemClass | 0x10002: // slot, value
			off = 4
		case SItemClass | 0x30003: // function parameter, slot, value, function
			off = 7
		default:
			return nil, fmt.Errorf("equipment class %d: unknown value layout %#x", i, obj.FlagsA&valueFlags)
		}

		handle := binary.LittleEndian.Uint16(obj.SubValues[off:])

		eq, ok := byHandle[handle]
		if !ok {
			return nil, fmt.Errorf("equipment class %d: missing handle %d", i, handle)
		}

		// The cell follows the item handle in both layouts. It belongs to
		// the object variant, not the shared stat definition.
		eq.Handle = handle
		eq.Image = binary.LittleEndian.Uint16(obj.SubValues[off+2:])
		items[i] = eq
	}

	return items, nil
}

func parseEquipment(text string) (map[string]Equipment, error) {
	items := make(map[string]Equipment)

	var (
		name    string
		eq      Equipment
		reading bool
	)

	fields := map[string]any{
		"maxshape": &eq.MaxDurability, "currentshape": &eq.Durability,
		"slot": &eq.Slot, "minstrength": &eq.Strength, "mindexterity": &eq.Dexterity,
		"armorclass": &eq.ArmorClass, "numdice": &eq.Dice, "dicetype": &eq.Sides, "diceadd": &eq.Add,
	}

	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		switch line {
		case "begin item":
			reading, name, eq = true, "", Equipment{}
		case "end item":
			if !reading || name == "" || eq.Slot == "" {
				return nil, fmt.Errorf("invalid item definition %q", name)
			}

			items[strings.ToLower(name)] = eq
			reading = false
		case "":
			continue
		default:
			if !reading {
				continue
			}

			key, raw, _ := strings.Cut(line, " ")
			switch key {
			case "name":
				if _, err := fmt.Sscanf(raw, "%q", &name); err != nil {
					return nil, err
				}
			case "onehanded":
				eq.Hands = 1
			case "charm":
				kind := strings.Trim(raw, `"`)
				switch kind {
				case "Backstab":
					eq.Backstab = true
				case "Dagger", "Sword", "Mace", "Axe", "Bow", "Crossbow", "Spear", "Hammer", "Staff":
					eq.WeaponType = kind
				}
			case "twohanded":
				eq.Hands = 2
			default:
				if dst := fields[key]; dst != nil {
					if _, err := fmt.Sscan(raw, dst); err != nil {
						return nil, fmt.Errorf("item property %q: %w", line, err)
					}
				}
			}
		}
	}

	return items, nil
}
