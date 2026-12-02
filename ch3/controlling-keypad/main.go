package main

import (
	"machine"
	"microcontroller-projects/ch3/keypad"
)

func main() {
	keypadDevice := keypad.Driver{}
	keypadDevice.Configure(machine.D10, machine.D9, machine.D8, machine.D7, machine.D6, machine.D5, machine.D4, machine.D3)

	for {
		key := keypadDevice.GetKey()

		if key != "" {
			println("Button: ", key)
		}
	}
}
