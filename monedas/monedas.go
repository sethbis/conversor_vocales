package monedas

import "fmt"

func main() {

	const usdToEur = 0.85
	const usdToGbp = 0.75
	const usdToKrw = 1409.91
	const usdToBtc = 0.0000091

	var opcion int
	var dolares float64

	fmt.Println(`
	Conversor de Moneda
	--------------------")
	1. Euros 
	2. Libras Esterlinas 
	3. Won Surcoreano 
	4. Bitcoin 
	Por favor, elige una opcion (1-4): ")`)

	fmt.Scanln(&opcion)

	fmt.Print("Ingresa la cantidad en dolares (USD): $")
	fmt.Scanln(&dolares)

	switch opcion {
	case 1:
		resultado := dolares * usdToEur
		fmt.Printf("$%.2f USD son %.2f Euros.\n", dolares, resultado)
	case 2:
		resultado := dolares * usdToGbp
		fmt.Printf("$%.2f USD son %.2f Libras Esterlinas.\n", dolares, resultado)
	case 3:
		resultado := dolares * usdToKrw
		fmt.Printf("$%.2f USD son %.2f Wones Surcoreanos.\n", dolares, resultado)
	case 4:
		resultado := dolares * usdToBtc
		fmt.Printf("$%.2f USD son %f Bitcoin.\n", dolares, resultado)
	default:
		fmt.Println("Opción no valida. Por favor, ejecuta el programa de nuevo y elige una opcion entre 1 y 4.")
	}
}
