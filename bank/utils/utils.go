package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func ReadFromFile(filename string) (float64, error) {
	data, _ := os.ReadFile(filename)
	value, err := strconv.ParseFloat(string(data), 64)

	if err != nil {
		return 0.0, errors.New("Non-numeric value in file!")
	}

	return value, nil
}

func WriteToFile(filename string, value float64) {
	text := fmt.Sprintf("%.2f", value)
	os.WriteFile(filename, []byte(text), 0644)
}
