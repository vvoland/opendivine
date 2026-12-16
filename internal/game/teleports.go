// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"grono.dev/opendivine/pkg/assets/location"
	"grono.dev/opendivine/pkg/assets/traps"
)

// Resolve trap destinations in this region only. Crossing maps also requires
// rebuilding the world and restoring its state.
func (g *Game) loadTeleports() ([]byte, map[uint32]image.Point, error) {
	startup := filepath.Join(g.gameDir, "main", "startup")

	data, err := os.ReadFile(filepath.Join(startup, "data.000"))
	if err != nil {
		return nil, nil, err
	}

	targets, err := traps.Teleports(data)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Open(filepath.Join(g.gameDir, "global", "location.001"))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	loc, err := location.Decode(f)
	if err != nil {
		return nil, nil, err
	}

	if loc.Tag != location.SubTagTraps {
		return nil, nil, fmt.Errorf("unexpected trap location tag %q", loc.Tag)
	}

	landings := make(map[uint32]image.Point)

	for id, index := range targets {
		if index >= uint32(len(loc.Records)) {
			return nil, nil, fmt.Errorf("trap %d: invalid location %d", id, index)
		}

		r := loc.Records[index]
		if int(r.V3) == g.region && r.V0 < worldXPx && r.V1 < worldYPx {
			landings[id] = image.Pt(int(r.V0), int(r.V1))
		}
	}

	heap, err := os.ReadFile(filepath.Join(startup, fmt.Sprintf("objects.x%d", g.region)))
	if err != nil {
		return nil, nil, err
	}

	return heap, landings, nil
}
