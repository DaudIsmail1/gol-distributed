package stubs

import "uk.ac.bris.cs/gameoflife/util"

var ProcessGol = "GolOperations.ProcessGol"
var AliveCells = "GolOperations.AliveCells"

type Params struct {
	Turns       int
	Threads     int
	ImageWidth  int
	ImageHeight int
}
type Response struct {
	World      [][]byte
	AliveCells []util.Cell
}

type Request struct {
	World  [][]byte
	Params Params
}
