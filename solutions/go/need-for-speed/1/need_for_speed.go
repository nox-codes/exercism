package speed

// TODO: define the 'Car' type struct
type Car struct {
	battery int
	batteryDrain int
	speed int
	distance int
}

type Track struct {
	distance int
}

// NewCar creates a new remote controlled car with full battery and given specifications.
func NewCar(speed, batteryDrain int) Car {
	newCar := Car {
		battery: 100,
		batteryDrain: batteryDrain,
		speed: speed,
		distance: 0,
	}

	return newCar
}

// TODO: define the 'Track' type struct

// NewTrack creates a new track
func NewTrack(distance int) Track {
	newTrack := Track { distance: distance }

	return newTrack
}

// Drive drives the car one time. If there is not enough battery to drive one more time,
// the car will not move.
func Drive(car Car) Car {

	if car.batteryDrain > car.battery {
		return car
	} else {
		car = Car {
			battery: car.battery - car.batteryDrain,
			distance: car.distance + car.speed,
			batteryDrain: car.batteryDrain,
			speed: car.speed,
			
		}
	
		return car	
	}
	
	
}

// CanFinish checks if a car is able to finish a certain track.
func CanFinish(car Car, track Track) bool {
	return car.battery >= (track.distance / car.speed * car.batteryDrain)
}
