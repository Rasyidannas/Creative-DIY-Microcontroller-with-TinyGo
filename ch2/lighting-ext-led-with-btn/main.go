package main

import (
	"machine"
)

func main() {
	outputConfig := machine.PinConfig{Mode: machine.PinOutput}
	inputConfig := machine.PinConfig{Mode: machine.PinInput}

	// Assign to digital pin 13
	led:= machine.D13
	led.Configure(outputConfig)

	// Assign to digital pin 2
	buttonInput := machine.D2
	buttonInput.Configure(inputConfig)

	for {
		// This true when button press
		if buttonInput.Get() {
			// turn on LED 
			led.High()
			// for not execute led.Low()
			continue
		}

		led.Low()
	}
}
