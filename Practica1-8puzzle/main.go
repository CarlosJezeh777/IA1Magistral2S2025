// El paquete 'main' es el punto de entrada de nuestra aplicación.
package main

import (
	"fmt"
	"strconv"

	// Importamos la librería Fyne para la GUI
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	// ¡Importante! Importamos nuestro propio paquete de lógica.
	// El nombre viene de lo que pusimos en 'go mod init'.
	"PRACTICA1-8PUZZLE/logic"
)

// Variables para el estado del tablero
var currentBoard = logic.FinalState
var labels [3][3]*widget.Label

// NUEVO: Variables para manejar la solución paso a paso
var solutionPath []*logic.State
var currentStepIndex int

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("8 Puzzle Solver - #IA1 #USAC")

	// --- Creación de la Cuadrícula ---
	puzzleGrid := container.NewGridWithColumns(3)
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			labels[r][c] = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
			puzzleGrid.Add(labels[r][c])
		}
	}

	// Inicializamos la UI con el tablero resuelto
	updateGridUI()

	// --- Creación de los Botones ---
	initButton := widget.NewButton("Iniciar (Reset)", func() {
		fmt.Println("Botón 'Iniciar' presionado")
		currentBoard = logic.FinalState
		// NUEVO: Reseteamos el camino de la solución
		solutionPath = nil
		currentStepIndex = 0
		updateGridUI()
	})

	scrambleButton := widget.NewButton("Desordenar", func() {
		fmt.Println("Botón 'Desordenar' presionado")
		currentBoard = logic.Scramble(50)
		// NUEVO: Reseteamos el camino de la solución al crear un nuevo puzzle
		solutionPath = nil
		currentStepIndex = 0
		updateGridUI()
	})

	solveButton := widget.NewButton("Resolver", func() {
		fmt.Println("Botón 'Resolver' presionado")
		// NUEVO: Reseteamos el camino por si el usuario estaba en modo paso a paso
		solutionPath = nil
		currentStepIndex = 0

		path := logic.Solve(currentBoard)
		if len(path) > 0 {
			finalState := path[len(path)-1]
			currentBoard = finalState.Board
			updateGridUI()
			fmt.Println("¡Puzzle resuelto!")
		}
	})

	stepByStepButton := widget.NewButton("Resolver Paso a Paso", func() {
		// NUEVO: Lógica completa para el botón paso a paso

		// 1. Si no hemos calculado la solución para este tablero, la calculamos ahora.
		if solutionPath == nil {
			fmt.Println("Calculando la solución por primera vez...")
			path := logic.Solve(currentBoard)
			if len(path) > 0 {
				solutionPath = path
				currentStepIndex = 0 // Empezamos en el paso inicial
				fmt.Println("Solución encontrada con", len(solutionPath)-1, "pasos.")
			} else {
				fmt.Println("No se pudo encontrar una solución.")
				return // Salimos si no hay solución
			}
		}

		// 2. Avanzamos al siguiente paso si no hemos llegado al final.
		if currentStepIndex < len(solutionPath)-1 {
			currentStepIndex++
			currentState := solutionPath[currentStepIndex]
			currentBoard = currentState.Board
			updateGridUI()
			fmt.Printf("Mostrando paso %d de %d\n", currentStepIndex, len(solutionPath)-1)
		} else {
			fmt.Println("¡Puzzle ya está resuelto (último paso)!")
		}
	})

	// Agrupamos los botones verticalmente
	controls := container.NewVBox(
		initButton,
		scrambleButton,
		solveButton,
		stepByStepButton, // NUEVO: El botón ahora tiene su lógica
	)

	// --- Organización de la Ventana Principal ---
	content := container.NewBorder(nil, controls, nil, nil, puzzleGrid)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(300, 320))
	myWindow.ShowAndRun()
}

// updateGridUI actualiza los números en la pantalla con el estado de 'currentBoard'.
func updateGridUI() {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			num := currentBoard[r][c]
			if num == 0 {
				labels[r][c].SetText("")
			} else {
				labels[r][c].SetText(strconv.Itoa(num))
			}
		}
	}
}
