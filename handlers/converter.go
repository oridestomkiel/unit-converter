package handlers

import (
	"fmt"
	"net/http"
	"strconv"
)

type ConversionResult struct {
	Value  float64
	Unit   string
	Result float64
}

// ConvertHandler handles the conversion requests
func ConvertHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	valueStr := r.FormValue("value")
	fromUnit := r.FormValue("from_unit")
	toUnit := r.FormValue("to_unit")
	conversionType := r.FormValue("type")

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<div class="result error">Valor inválido</div>`)
		return
	}

	var result float64
	var resultStr string

	switch conversionType {
	case "length":
		result = convertLength(value, fromUnit, toUnit)
	case "weight":
		result = convertWeight(value, fromUnit, toUnit)
	case "temperature":
		result = convertTemperature(value, fromUnit, toUnit)
	default:
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<div class="result error">Tipo de conversão inválido</div>`)
		return
	}

	resultStr = fmt.Sprintf("%.4f", result)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<div class="result success">
		<strong>Resultado:</strong> %s %s = <span class="highlight">%s %s</span>
	</div>`, valueStr, getUnitLabel(fromUnit), resultStr, getUnitLabel(toUnit))
}

// convertLength converts length units
func convertLength(value float64, from, to string) float64 {
	// Convert to meters first
	var meters float64
	switch from {
	case "m":
		meters = value
	case "km":
		meters = value * 1000
	case "ft":
		meters = value * 0.3048
	case "mi":
		meters = value * 1609.34
	default:
		return 0
	}

	// Convert from meters to target unit
	switch to {
	case "m":
		return meters
	case "km":
		return meters / 1000
	case "ft":
		return meters / 0.3048
	case "mi":
		return meters / 1609.34
	default:
		return 0
	}
}

// convertWeight converts weight units
func convertWeight(value float64, from, to string) float64 {
	// Convert to kilograms first
	var kg float64
	switch from {
	case "kg":
		kg = value
	case "g":
		kg = value / 1000
	case "lb":
		kg = value * 0.453592
	case "oz":
		kg = value * 0.0283495
	default:
		return 0
	}

	// Convert from kilograms to target unit
	switch to {
	case "kg":
		return kg
	case "g":
		return kg * 1000
	case "lb":
		return kg / 0.453592
	case "oz":
		return kg / 0.0283495
	default:
		return 0
	}
}

// convertTemperature converts temperature units
func convertTemperature(value float64, from, to string) float64 {
	// Convert to Celsius first
	var celsius float64
	switch from {
	case "C":
		celsius = value
	case "F":
		celsius = (value - 32) * 5 / 9
	case "K":
		celsius = value - 273.15
	default:
		return 0
	}

	// Convert from Celsius to target unit
	switch to {
	case "C":
		return celsius
	case "F":
		return (celsius * 9 / 5) + 32
	case "K":
		return celsius + 273.15
	default:
		return 0
	}
}

// getUnitLabel returns the full label for a unit
func getUnitLabel(unit string) string {
	labels := map[string]string{
		// Length
		"m":  "metros",
		"km": "quilômetros",
		"ft": "pés",
		"mi": "milhas",
		// Weight
		"kg": "quilogramas",
		"g":  "gramas",
		"lb": "libras",
		"oz": "onças",
		// Temperature
		"C": "Celsius",
		"F": "Fahrenheit",
		"K": "Kelvin",
	}

	if label, ok := labels[unit]; ok {
		return label
	}
	return unit
}
