// Package weather is an application that is used to store details about the weather in a certain location.
package weather

var (
	// CurrentCondition stores the current weather condition of a city.
	CurrentCondition string
	 // CurrentLocation stores the current city location.
	CurrentLocation  string
)

// Forecast function accepts the city and it's current weather condition as arguments and stores those arguments in the CurrentLocation and CurrentCondition variables then returns a string containing the CurrentLocation and describing it's condition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
