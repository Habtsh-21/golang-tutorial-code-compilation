package conversion

import (
	"errors"
	"strconv"
)

func StringToFloat(stringList []string) ([]float64, error) {
	var result []float64
	for _, val := range stringList {
		floatValue, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return nil, errors.New("Failed to convert")
		}
		result = append(result, floatValue)

	}

	return result, nil
}
