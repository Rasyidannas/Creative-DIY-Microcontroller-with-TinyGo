package main

import (
	"machine"
	"time"
)

var stopTraffic bool

func main() {
	stopTraffic = false

	outputConfig := machine.PinConfig{Mode: machine.PinOutput}
	inputConfig := machine.PinConfig{Mode: machine.PinInput}

	// Assign to digital pin 11
	greenLED := machine.D11
	greenLED.Configure(outputConfig)

	// Assign to digital pin 12
	yellowLED := machine.D12
	yellowLED.Configure(outputConfig)

	// Assign to digital pin 13
	redLED := machine.D13
	redLED.Configure(outputConfig)

	// Assign pedestrian green led to digital pin 4
	pedestrianGreen := machine.D4
	pedestrianGreen.Configure(outputConfig)

	// Assign pedestrian red led to digital pin 5
	pedestrianRed := machine.D5
	pedestrianRed.Configure(outputConfig)

	// Assing for button in digital pin 2
	buttonInput := machine.D2
	buttonInput.Configure(inputConfig)

	pedestrianRed.High()
	pedestrianGreen.Low()

	go trafficLights(redLED, greenLED, yellowLED, pedestrianRed, pedestrianGreen)

	for {
		if buttonInput.Get() {
			stopTraffic = true
		}
		time.Sleep(50 * time.Millisecond)
	}
} 

func trafficLights(redLED, greenLED, yellowLED, pedestrianRed, pedestrianGreen machine.Pin) {
	for {
		if stopTraffic {
			redLED.High()
			yellowLED.Low()
			greenLED.Low()

			pedestrianGreen.High()
			pedestrianRed.Low()
			time.Sleep(3 * time.Second)

			pedestrianGreen.Low()
			pedestrianRed.High()

			stopTraffic = false
		} else {
			pedestrianGreen.Low()
			pedestrianRed.High()
		}

		redLED.High()
		time.Sleep(time.Second)
		yellowLED.High()
		time.Sleep(time.Second)
		redLED.Low()
		yellowLED.Low()
		greenLED.High()
		time.Sleep(time.Second)
		greenLED.Low()
		yellowLED.High()
		time.Sleep(time.Second)
		yellowLED.Low()
	}
}
