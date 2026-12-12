package cars

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
	return float64(float64(productionRate) * (successRate/100))
	// panic("CalculateWorkingCarsPerHour not implemented")
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
	return (int(float64(productionRate) * (successRate/100)) / 60)
	// panic("CalculateWorkingCarsPerMinute not implemented")
}

// CalculateCost works out the cost of producing the given number of cars.
func CalculateCost(carsCount int) uint {
	carCountGroup := carsCount / 10
	carsCountRem := carsCount % 10

	carCountGroupCost := carCountGroup * 95000
	carsCountRemCost := carsCountRem * 10000

	return (uint(carCountGroupCost + carsCountRemCost))
	// panic("CalculateCost not implemented")
}
