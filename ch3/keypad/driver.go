package keypad

import "machine"

type Driver struct {
	inputEnabled bool
	lastColumn int
	lastRow int
	columns [4]machine.Pin
	rows [4]machine.Pin
	mapping [4][4]string
}

func (keypad *Driver)Configure(r4, r3, r2, r1, c4, c3, c2, c1 machine.Pin) {
	// Columns are inputs with pull-ups: they read high when idle and low
	// when a pressed key in the active row connects them to ground.
	inputConfig := machine.PinConfig{Mode: machine.PinInputPullup}

	// Rows are outputs: the scan drives one row low at a time to select it.
	outputConfig := machine.PinConfig{Mode: machine.PinOutput}

	// Configure the four column pins as inputs.
	c4.Configure(inputConfig)
	c3.Configure(inputConfig)
	c2.Configure(inputConfig)
	c1.Configure(inputConfig)

	// Store columns in c4, c3, c2, c1 order.
	keypad.columns = [4]machine.Pin{c4, c3, c2, c1}

	// Configure the four row pins as outputs.
	r4.Configure(outputConfig)
	r3.Configure(outputConfig)
	r2.Configure(outputConfig)
	r1.Configure(outputConfig)

	// Store rows in r4, r3, r2, r1 order.
	keypad.rows = [4]machine.Pin{r4, r3, r2, r1}

	// Key labels indexed by [row][column].
	keypad.mapping = [4][4]string{
		{"1", "2", "3", "A"},
		{"4", "5", "6", "B"},
		{"7", "8", "9", "C"},
		{"*", "0", "#", "D"},
	}
	
	// Ready to accept the first key press.
	keypad.inputEnabled = true
	keypad.lastColumn = -1
	keypad.lastRow = -1
}

func (keypad *Driver) GetIndices() (int, int) {
	for rowIndex := range keypad.rows{
		rowPin := keypad.rows[rowIndex]

		// Low() drives this row to 0V to select it for scanning.
		// A pressed key in this row will pull its column low.
		rowPin.Low()
		
		for columnIndex := range keypad.columns {
			columnPin := keypad.columns[columnIndex]

			// Get() returns true when the pin is high and false when it is low.
			// Columns use pull-ups, so high means not pressed and low means pressed.
			// New press: !Get() (low) means the key at this row/column is down,
			// and inputEnabled makes sure we only report it once.
			if !columnPin.Get() && keypad.inputEnabled {
				keypad.inputEnabled = false
				keypad.lastColumn = columnIndex
				keypad.lastRow = rowIndex
				return keypad.lastRow, keypad.lastColumn
			}

			// Released: Get() (high) means the same key from the last press
			// is no longer pulled low, so re-arm input for the next press.
			if columnPin.Get() &&
				columnIndex == keypad.lastColumn &&
				rowIndex == keypad.lastRow &&
				!keypad.inputEnabled {
					keypad.inputEnabled = true
				}
		}

		// High() drives the row back to VCC to deselect it after scanning.
		rowPin.High()
	}
	return -1, -1
}

func (keypad *Driver) GetKey() string {
	row, column := keypad.GetIndices()

	if row == -1 && column == -1 {
		return ""
	}

	return keypad.mapping[row][column]
}
