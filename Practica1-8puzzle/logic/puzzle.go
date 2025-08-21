package logic

import (
	"container/heap"
	"math/rand"
	"time"
)

// --- ESTRUCTURAS DE DATOS ---

var FinalState = [3][3]int{
	{1, 2, 3},
	{4, 5, 6},
	{7, 8, 0},
}

// Representa una posición en el tablero
type position struct {
	row, col int
}

// Guarda la posición final de cada número para no recalcularla siempre
var finalPositions map[int]position

func init() {
	finalPositions = make(map[int]position)
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			finalPositions[FinalState[r][c]] = position{r, c}
		}
	}
}

type State struct {
	Board    [3][3]int
	EmptyRow int
	EmptyCol int
	G        int    // Coste desde el inicio
	H        int    // Heurística hasta el final
	Parent   *State // Estado padre para reconstruir el camino
	index    int    // Índice del item en el heap.
}

// F calcula el coste total (g + h)
func (s *State) F() int {
	return s.G + s.H
}

func NewState(board [3][3]int, g int, parent *State) *State {
	s := &State{Board: board, G: g, Parent: parent}
	s.findEmpty()
	s.H = s.calculateManhattanDistance()
	return s
}

func (s *State) findEmpty() {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if s.Board[r][c] == 0 {
				s.EmptyRow, s.EmptyCol = r, c
				return
			}
		}
	}
}

func (s *State) calculateManhattanDistance() int {
	dist := 0
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			val := s.Board[r][c]
			if val != 0 {
				target := finalPositions[val]
				dist += abs(r-target.row) + abs(c-target.col)
			}
		}
	}
	return dist
}

// --- LÓGICA DE SCRAMBLE ---

// (El código de Scramble que te di antes va aquí - ya está incluido abajo)
func Scramble(nSteps int) [3][3]int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	board := FinalState
	emptyRow, emptyCol := 2, 2
	var lastMove int = -1
	for i := 0; i < nSteps; i++ {
		possibleMoves := []int{}
		if emptyRow > 0 && lastMove != 1 {
			possibleMoves = append(possibleMoves, 0)
		}
		if emptyRow < 2 && lastMove != 0 {
			possibleMoves = append(possibleMoves, 1)
		}
		if emptyCol > 0 && lastMove != 3 {
			possibleMoves = append(possibleMoves, 2)
		}
		if emptyCol < 2 && lastMove != 2 {
			possibleMoves = append(possibleMoves, 3)
		}
		if len(possibleMoves) == 0 { // Si se acorrala, permitir el movimiento inverso
			i-- // No contar este paso, reintentar
			lastMove = -1
			continue
		}
		move := possibleMoves[r.Intn(len(possibleMoves))]
		switch move {
		case 0: // Arriba
			board[emptyRow][emptyCol], board[emptyRow-1][emptyCol] = board[emptyRow-1][emptyCol], board[emptyRow][emptyCol]
			emptyRow--
			lastMove = 0
		case 1: // Abajo
			board[emptyRow][emptyCol], board[emptyRow+1][emptyCol] = board[emptyRow+1][emptyCol], board[emptyRow][emptyCol]
			emptyRow++
			lastMove = 1
		case 2: // Izquierda
			board[emptyRow][emptyCol], board[emptyRow][emptyCol-1] = board[emptyRow][emptyCol-1], board[emptyRow][emptyCol]
			emptyCol--
			lastMove = 2
		case 3: // Derecha
			board[emptyRow][emptyCol], board[emptyRow][emptyCol+1] = board[emptyRow][emptyCol+1], board[emptyRow][emptyCol]
			emptyCol++
			lastMove = 3
		}
	}
	return board
}

// --- IMPLEMENTACIÓN DE LA COLA DE PRIORIDAD (HEAP) ---

type PriorityQueue []*State

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// Queremos que Pop nos dé el de menor coste F.
	return pq[i].F() < pq[j].F()
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*State)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

// --- LÓGICA DEL SOLVER A* ---

func Solve(board [3][3]int) []*State {
	start := NewState(board, 0, nil)

	// La "open list" es nuestra cola de prioridad
	openSet := make(PriorityQueue, 0)
	heap.Push(&openSet, start)

	// El "closed set" guarda los estados ya visitados para no repetirlos
	// Usamos un mapa donde la clave es el tablero convertido a string
	closedSet := make(map[[3][3]int]bool)

	for openSet.Len() > 0 {
		// Sacamos el estado con menor coste F de la cola
		current := heap.Pop(&openSet).(*State)

		// 🏆 ¡Objetivo encontrado!
		if current.Board == FinalState {
			return reconstructPath(current)
		}

		// Marcamos el estado actual como visitado
		closedSet[current.Board] = true

		// Exploramos los vecinos (movimientos posibles)
		for _, neighborBoard := range getNeighbors(current) {
			// Si el vecino ya fue visitado, lo ignoramos
			if _, found := closedSet[neighborBoard]; found {
				continue
			}

			neighborState := NewState(neighborBoard, current.G+1, current)

			// Lo añadimos a la lista de pendientes para explorar
			heap.Push(&openSet, neighborState)
		}
	}

	return nil // No se encontró solución
}

func getNeighbors(s *State) [][3][3]int {
	var neighbors [][3][3]int
	r, c := s.EmptyRow, s.EmptyCol
	moves := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // Arriba, Abajo, Izq, Der

	for _, move := range moves {
		newR, newC := r+move[0], c+move[1]
		if newR >= 0 && newR < 3 && newC >= 0 && newC < 3 {
			newBoard := s.Board
			newBoard[r][c], newBoard[newR][newC] = newBoard[newR][newC], newBoard[r][c]
			neighbors = append(neighbors, newBoard)
		}
	}
	return neighbors
}

func reconstructPath(end *State) []*State {
	path := make([]*State, 0)
	for current := end; current != nil; current = current.Parent {
		path = append(path, current)
	}
	// Invertimos el camino para tenerlo desde el inicio hasta el final
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
