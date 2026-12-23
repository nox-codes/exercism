package lasagnamaster

const defaultConstantPrepTime = 2
const amountForNoodles = 50 // grams
const amountForSauce float64 = 0.2 // liters

// Estimate Prep time
func PreparationTime(layers[] string, time int) int {
	if time == 0 {
			return len(layers) * defaultConstantPrepTime
	}
	return len(layers) * time
}

// Computes amount of Noodles and Sauce needed
func Quantities(layers []string) (noodleQuantity int, sauceQuantity float64) {
	var noodlesCount int
	var sauceCount float64
	for _, v := range layers {
		if v == "sauce" {
			sauceCount++
		} else if v == "noodles" {
			noodlesCount++
		}
	}

	return noodlesCount * amountForNoodles, sauceCount * amountForSauce
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendsList []string, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}
// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(slice []float64, num int) []float64 {
	var newSlice = make([]float64, len(slice))
	for i := range newSlice {
		newSlice[i] = slice[i] * float64(num) / 2
	}

	return newSlice
}
// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
