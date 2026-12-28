// SPDX-License-Identifier: GPL-3.0-only

package objects

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
)

type DurabilityRule struct {
	Prefix                   string
	Level, Weight, Low, High int
}

// DurabilityRules reads the type 6 modifiers from the localized itemgen.cmp.
func DurabilityRules(data []byte) ([]DurabilityRule, error) {
	var err error

	word := func() int {
		if len(data) < 4 {
			err = io.ErrUnexpectedEOF
			return 0
		}

		v := int(int32(binary.LittleEndian.Uint32(data)))
		data = data[4:]

		return v
	}
	text := func() string {
		n := word()
		if n < 0 || n > len(data) {
			err = io.ErrUnexpectedEOF
			return ""
		}

		s := strings.TrimSuffix(string(data[:n]), "\x00")
		data = data[n:]

		return s
	}

	if word() != -2 {
		return nil, errors.New("invalid item generator version")
	}

	var rules []DurabilityRule

	for range word() {
		kind, level, weight := word(), word(), word()
		word() // exclusion group
		word() // value adjustment

		prefix := text()
		text() // suffix

		for range 5 {
			word()
		} // slot flags and modifier id

		switch kind {
		case 1, 2, 7:
			word()
			word()
		case 3:
			word()
			word()
			word()
		case 4:
			word()
			word()
			word()
			text()
		case 5:
			word()
		case 6:
			low, high := word(), word()
			if weight <= 0 || high < low {
				return nil, fmt.Errorf("invalid durability modifier %q", prefix)
			}

			rules = append(rules, DurabilityRule{prefix, level, weight, low, high})
		default:
			return nil, fmt.Errorf("unknown generator type %d", kind)
		}

		if err != nil {
			return nil, err
		}
	}

	if err != nil || len(data) != 0 || len(rules) == 0 {
		return nil, errors.New("invalid item generator table")
	}

	return rules, nil
}
