package temp

func DerateFactor(celsius float64) float64 {
	if celsius >= 700 {
		return 0.4
	}
	if celsius >= 620 {
		return 0.7
	}
	return 1.0
}

func FaultThreshold() float64 {
	return 700
}
