package main

type petState map[string]int

// makes use of map to track the state of each condition for the pet, this makes for quicker lookups and updates of the pet's condition values.
// Each condition is represented as a key in the map with its corresponding value indicating the current state (0-100).
// Because a product like nutramed targets multiple conditions i.e ["joint","liver"], the map allows for easy adjustment of each relevant condition's state when a product is applied.
// otherwise if the products only targeted a single condition, a simpler data structure such as a slice could have sufficed.

func newDefaultPetState() petState {
	state := make(petState, len(conditions))
	// usage of loop to initialize each condition with a default value of 60
	for _, condition := range conditions {
		state[condition] = 60
	}
	return state
}

func (p petState) clone() petState {
	copyState := make(petState, len(p))
	for k, v := range p {
		copyState[k] = v
	}
	return copyState
}

func adjust(value, delta int) int {
	value += delta
	// usage of if statements to ensure the value stays within the valid range of 0-100
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func (p petState) valid() bool {
	if len(p) != len(conditions) {
		return false
	}
	for _, condition := range conditions {
		value, ok := p[condition]
		if !ok || value < 0 || value > 100 {
			return false
		}
	}
	return true
}

func careForPet(p petState, action string) (petState, bool) {
	next := p.clone()
	// usage of switch statement to handle different actions for the pet, such as ticking time or applying a product
	switch action {
	case "tick":
		for _, condition := range conditions {
			next[condition] = adjust(next[condition], -2)
		}
		return next, true
	default:
		prod, ok := findProduct(action)
		if !ok {
			return next, false
		}
		for _, condition := range prod.Conditions {
			next[condition] = adjust(next[condition], 20)
		}
		return next, true
	}
}
