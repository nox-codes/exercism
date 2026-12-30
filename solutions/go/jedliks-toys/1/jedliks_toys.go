package jedlik

import "fmt"

func (car *Car) Drive() {
	if car.battery < car.batteryDrain {
		return
	}
	*car = Car{
		speed: car.speed,
		batteryDrain: car.batteryDrain,
		battery: car.battery - car.batteryDrain,
		distance: car.speed + car.distance,
	} 
}

func (car *Car) DisplayDistance() string {
	return fmt.Sprintf("Driven %d meters", car.distance)
}

func (car *Car) DisplayBattery() string {
	return fmt.Sprintf("Battery at %d%%", car.battery)
}

func (car *Car) CanFinish(trackDistance int) bool {
	return trackDistance <= (car.battery / car.batteryDrain * car.speed)
}
