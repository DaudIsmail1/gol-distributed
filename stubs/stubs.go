package stubs

import "uk.ac.bris.cs/gameoflife/util"

var ProcessGol = "GolOperations.ProcessGol"
var AliveCells = "GolOperations.AliveCells"
var CurrentState = "GolOperations.CurrentState"
var PauseGame = "GolOperations.PauseGame"
var UnpauseGame = "GolOperations.UnpauseGame"
var ShouldQuit = "GolOperations.ShouldQuit"
var WorkerProcess = "Worker.WorkerProcess"

type Params struct {
	Turns       int
	Threads     int
	ImageWidth  int
	ImageHeight int
}
type Response struct {
	World          [][]byte
	AliveCells     []util.Cell
	CompletedTurns int
	CurrentWorld   [][]byte
}

type Request struct {
	World  [][]byte
	Params Params
	StartY int
	EndY   int
}
