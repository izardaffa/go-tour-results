package main

import (
	"fmt"
)

func Sqrt(x float64) float64 {
	z := 1.0

	for {
		result := z - (z * z - x) / (2*z)

		if (abs(result - z) < 0.000001) {
			break
		}

		z = result

	}

	return z
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}

	return x
}

func main() {
	fmt.Println(Sqrt(2))
}
