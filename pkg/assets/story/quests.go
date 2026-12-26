// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"bufio"
	"bytes"
	"fmt"
)

// Quest is one localized three-line record in diary_quests.txt.
type Quest struct {
	Title, Description string
}

func DecodeQuests(data []byte) (map[uint32]Quest, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	quests := make(map[uint32]Quest)

	for scanner.Scan() {
		var id, parent, flags uint32
		if _, err := fmt.Sscan(scanner.Text(), &id, &parent, &flags); err != nil {
			return nil, fmt.Errorf("story: invalid quest header: %w", err)
		}

		if _, exists := quests[id]; exists || !scanner.Scan() {
			return nil, fmt.Errorf("story: duplicate or truncated quest %d", id)
		}

		title := scanner.Text()
		if !scanner.Scan() {
			return nil, fmt.Errorf("story: missing quest description %d", id)
		}

		quests[id] = Quest{Title: title, Description: scanner.Text()}
	}

	return quests, scanner.Err()
}
