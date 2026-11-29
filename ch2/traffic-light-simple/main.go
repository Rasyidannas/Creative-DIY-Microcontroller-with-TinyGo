package main

import (
	"machine"
	"time"
)

func main() {
	outputConfig := machine.PinConfig{Mode: machine.PinOutput}

	// Assign to digital pin 13 
	redLED := machine.D13
	redLED.Configure(outputConfig)

	// Assign to digital pin 12
	yellowLED := machine.D12
	yellowLED.Configure(outputConfig)

	// Assign to digital pin 11
	greedLED := machine.D11
	greedLED.Configure(outputConfig)

	for {
		// Turn on RED led
		redLED.High()
		// Wait for a second
		time.Sleep(time.Second)

		// Turn on YELLOW led
		yellowLED.High()
		// Wait for a second
		time.Sleep(time.Second)

		// Turn off a RED & YELLOW led
		redLED.Low()
		yellowLED.Low()
		// Turn on a GREEN led
		greedLED.High()
		// Wait for a second
		time.Sleep(time.Second)

		// Turn of a GREEN led
		greedLED.Low()
		// Turn on YELLOW led
		yellowLED.High()
		// Wait for a second
		time.Sleep(time.Second)
		// Turn of YELLOW led
		yellowLED.Low()
	}
}
