package steam

func TurbinePower(steamFlow float64) float64 {
	if steamFlow <= 0 {
		return 0
	}
	return steamFlow * 0.85
}
