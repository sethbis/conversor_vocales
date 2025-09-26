package vocales

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// IniciarConteoDeVocales contiene todo el proceso del programa de vocales.
func IniciarConteoDeVocales() {
	fmt.Print("Escribe una frase: ")
	reader := bufio.NewReader(os.Stdin)
	frase, _ := reader.ReadString('\n')

	conteo := map[rune]int{
		'a': 0, 'e': 0, 'i': 0, 'o': 0, 'u': 0,
	}

	for _, letra := range strings.ToLower(frase) {
		if _, existe := conteo[letra]; existe {
			conteo[letra]++
		}
	}

	fmt.Println("\n--- Conteo de vocales ---")
	for vocal, cantidad := range conteo {
		fmt.Printf("La vocal '%c' aparece %d veces.\n", vocal, cantidad)
	}
}
