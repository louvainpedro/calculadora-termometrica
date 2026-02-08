package main

import (
	"fmt"
	"strings"
)

func convertHeatScale(convertFrom, convertTo string, temperature float64) (float64, error) {
	from := strings.ToUpper(strings.TrimSpace(convertFrom))
	to := strings.ToUpper(strings.TrimSpace(convertTo))
	conversionId := from + "_" + to

	if from == to {
		return temperature, nil
	}

	switch conversionId {
	case "C_K":
		// K = C + 273.15
		return (temperature + 273.15), nil
	case "C_F":
		// F = (C × 9/5) + 32
		return ((temperature * (9.0 / 5)) + 32), nil
	case "K_C":
		// C = K − 273.15
		return (temperature - 273.15), nil
	case "K_F":
		// F = (K − 273.15) × 9/5 + 32
		return (((temperature - 273.15) * (9.0 / 5)) + 32), nil
	case "F_C":
		// C = (F − 32) × 5/9
		return ((temperature - 32) * (5.0 / 9)), nil
	case "F_K":
		// K = (F − 32) × 5/9 + 273.15
		return (((temperature - 32) * (5.0 / 9)) + 273.15), nil
	default:
		return 0, fmt.Errorf("Erro")
	}
}

func main() {
	var inputScale string
	var outputScale string
	var inputTemp float64
	var outputTemp float64

	fmt.Println("Passe a escala de entrada (C, F, K): ")
	fmt.Scanln(&inputScale)

	fmt.Println("Passe a escala de saída (C, F, K): ")
	fmt.Scanln(&outputScale)

	fmt.Println("Agora digite a temperatura com ponto: ")
	fmt.Scanln(&inputTemp)

	outputTemp, conversionErr := convertHeatScale(inputScale, outputScale, inputTemp)

	if conversionErr != nil {
		fmt.Println(conversionErr)
	} else {
		msgSucess := fmt.Sprintf("Sua temperatura convertida de %s para %s é: %.2f°%s", strings.ToUpper(inputScale), strings.ToUpper(outputScale), outputTemp, strings.ToUpper(outputScale))

		fmt.Println(msgSucess)
	}

}
