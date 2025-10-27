package stubs

var ProcessGol = "GolOperations.ProcessGol"

type Params struct {
	Turns       int
	Threads     int
	ImageWidth  int
	ImageHeight int
}
type Response struct {
	World [][]byte
}

type Request struct {
	World  [][]byte
	Params Params
}
