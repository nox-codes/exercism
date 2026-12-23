package lasagnamaster

const defaultConstantPrepTime = 2
const amountForNoodles = 50 // grams
const amountForSauce float64 = 0.2 // liters

func PreparationTime(layers[] string, time int) int {
	if time == 0 {
			return len(layers) * defaultConstantPrepTime
	}
	return len(layers) * time
}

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

func AddSecretIngredient(friendsList []string, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

func ScaleRecipe(slice []float64, num int) []float64 {
	var newSlice = make([]float64, len(slice))
	for i := range newSlice {
		newSlice[i] = slice[i] * float64(num) / 2
	}

	return newSlice
}
