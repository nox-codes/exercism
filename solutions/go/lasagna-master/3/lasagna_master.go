package lasagnamaster

const (
	defaultConstantPrepTime         = 2
	amountForNoodles                = 50  // grams
	amountForSauce          float64 = 0.2 // liters
)

func PreparationTime(layers []string, time int) int {
	var amountOfLayers = len(layers)
	if time == 0 {
		return amountOfLayers * defaultConstantPrepTime
	}
	return amountOfLayers * time
}

func Quantities(layers []string) (int, float64) {
	var noodlesCount int
	var sauceCount float64
	for _, v := range layers {
		switch v {
		case "sauce":
			sauceCount++
		case "noodles":
			noodlesCount++
		}
	}

	return noodlesCount * amountForNoodles, sauceCount * amountForSauce
}

func AddSecretIngredient(friendsList, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

func ScaleRecipe(slice []float64, num int) []float64 {
	var newSlice = make([]float64, len(slice))
	for i := range newSlice {
		newSlice[i] = slice[i] * float64(num) / 2
	}

	return newSlice
}
