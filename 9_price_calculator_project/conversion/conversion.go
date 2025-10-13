package conversion

import (
	"strconv"
)

func StringsToFloats(strings []string) ([]float64, error) {
	var floats []float64

	for _, line := range strings {
		floatPrice, err := strconv.ParseFloat((line), 64)

		if err != nil {
			return nil, err
		}

		floats = append(floats, floatPrice)

	}
	return floats, nil

}
