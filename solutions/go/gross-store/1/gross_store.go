package gross


// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	return map[string]int {
		"dozen": 12,
		"quarter_of_a_dozen": 3,
		"half_of_a_dozen": 6,
		"small_gross": 120,
		"gross": 144,
		"great_gross": 1728,
	}
}

// NewBill creates a new bill.
func NewBill() map[string]int {
	bill :=  make(map[string]int)
	return bill
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
	qty, exists := units[unit]
	if !exists {
		return false
	}
	bill[item] += qty
	return true
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	billQty, billExists := bill[item]
	if !billExists {
		return false
	}	
	
	unitQty, unitExists := units[unit]
	if !unitExists {
		return false
	}

	rem := billQty - unitQty
	if rem >= 0 {
		if rem == 0 {
			delete(bill, item)
			return true
		}
		bill[item] = rem
		return true
	}
	return false
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
	qty, exists := bill[item]
	return qty, exists
}
