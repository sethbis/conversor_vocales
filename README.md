# Paquete: conversor_vocales 

Este paquete incluye dos funcionalidades principales:

1. **Conversor de monedas:** Convierte dólares (USD) a:
- Euros (EUR)
- Libras Esterlinas (GBP)
- Won Surcoreano (KRW)
- Bitcoin (BTC)

2. **Contador de vocales:** Cuenta cuántas veces aparece cada vocal (`a, e, i, o, u`) en una frase ingresada por el usuario.

## Instalación 

Clona este repositorio e instala el paquete en tu proyecto Go:

```bash
git clone https://github.com/sethbis/conversor_vocales.git
cd conversor_vocales
go mod tidy

# O desde otro proyecto:

go get github.com/sethbis/conversor_vocales
#----------------------------------------------------------------------------------------------------------- 

# Ejemplo de uso desde un nuevo proyecto

package main

import (
    "github.com/sethbis/conversor_vocales/monedas"
    "github.com/sethbis/conversor_vocales/vocales"
)

func main() {
    // Ejecuta el conversor de monedas
    monedas.IniciarConversor()

    // Ejecuta el contador de vocales
    vocales.IniciarConteoDeVocales()
}

