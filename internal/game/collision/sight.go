// SPDX-License-Identifier: GPL-3.0-only

package collision

// ClearSight checks both endpoints and the intervening cells on the iso grid.
// Traverse the major axis in increasing order for consistent tie breaking.
func (g *Grid) ClearSight(x0, y0, x1, y1 int) bool {
	u, v := CellUV(x0, y0)
	endU, endV := CellUV(x1, y1)
	dU := max(u, endU) - min(u, endU)
	dV := max(v, endV) - min(v, endV)

	steep := dV > dU
	if steep {
		u, v, endU, endV = v, u, endV, endU
		dU, dV = dV, dU
	}

	if u > endU {
		u, v, endU, endV = endU, endV, u, v
	}

	step := 1
	if endV < v {
		step = -1
	}

	err := 2*dV - dU

	for ; u <= endU; u++ {
		a, b := u, v
		if steep {
			a, b = v, u
		}

		if g.BlockedUV(a, b, MaskSight|MaskDoorClosed) {
			return false
		}

		if err >= 0 {
			v += step
			err -= 2 * dU
		}

		err += 2 * dV
	}

	return true
}
