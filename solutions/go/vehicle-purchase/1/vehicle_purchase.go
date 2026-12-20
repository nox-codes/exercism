package purchase

// NeedsLicense determines whether a license is needed to drive a type of vehicle. Only "car" and "truck" require a license.
func NeedsLicense(kind string) bool {
	return kind == "car" || kind == "truck"
 	// panic("NeedsLicense not implemented")
}

// ChooseVehicle recommends a vehicle for selection. It always recommends the vehicle that comes first in lexicographical order.
func ChooseVehicle(option1, option2 string) string {
	if option1 < option2 {
		return option1 + " is clearly the better choice."
	}	else {
		return option2 + " is clearly the better choice."
	}
	
	// panic("ChooseVehicle not implemented")
}

// CalculateResellPrice calculates how much a vehicle can resell for at a certain age.
func CalculateResellPrice(originalPrice, age float64) float64 {
	var percent float64
	
	if (age < 3) {
		percent = 0.8
	}	else if (10 > age && age >= 3) {
		percent = 0.7
	}	else {
		percent = 0.5
	}

	return originalPrice * percent
	// panic("CalculateResellPrice not implemented")
}
