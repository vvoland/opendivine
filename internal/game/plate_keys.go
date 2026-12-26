// SPDX-License-Identifier: GPL-3.0-only

package game

// Keep shortcut precedence deterministic even for conflicting bindings.
var plateKeys = [...]struct {
	action int
	plate  plate
}{
	{statusKey, statusPlate},
	{inventoryKey, bagPlate},
	{equipmentKey, gearPlate},
}
