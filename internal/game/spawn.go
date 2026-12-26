// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"os"

	"grono.dev/opendivine/pkg/assets/location"
)

// Spawn is a named starting position in global/location.000.
type Spawn struct {
	X, Y   float64
	Region int
}

// ReadSpawn returns the "stps_hero" record from
// <gamedataDir>/global/location.000.
func ReadSpawn(gamedataDir string) (Spawn, error) {
	s, err := readSpawn(gamedataDir, "stps_hero")
	if err != nil {
		return Spawn{X: worldXPx / 2, Y: worldYPx / 2}, err
	}

	return s, nil
}

func readLocations(gamedataDir string) (*location.File, error) {
	f, err := os.Open(gamedataDir + "/global/location.000")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return location.Decode(f)
}

func readSpawn(gamedataDir, name string) (Spawn, error) {
	loc, err := readLocations(gamedataDir)
	if err != nil {
		return Spawn{}, err
	}

	for _, r := range loc.Records {
		if r.Name == name {
			return Spawn{X: float64(r.V0), Y: float64(r.V1), Region: int(r.V3)}, nil
		}
	}

	return Spawn{}, fmt.Errorf("no %s record in location.000", name)
}
