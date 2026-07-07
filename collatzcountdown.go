package piscine

func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}

	step := 0
	current := start

	for current != 1 {
		if current%2 == 0 {
			current = current / 2
		} else {
			current = current*3 + 1
		}
		step++

	}

	return step
}
