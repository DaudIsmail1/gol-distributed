package main

import (
	"flag"
	"log"
	"math/rand"
	"net"
	"net/rpc"
	"sync"
	"time"

	"uk.ac.bris.cs/gameoflife/stubs"
	"uk.ac.bris.cs/gameoflife/util"
)

type GolOperations struct{}

var world [][]byte
var turn int
var worldMutex sync.Mutex
var isPaused bool
var shouldQuit bool

func (s *GolOperations) CurrentState(req stubs.Request, res *stubs.Response) (err error) {
	res.CurrentWorld = world
	res.CompletedTurns = turn
	return
}
func (s *GolOperations) AliveCells(req stubs.Request, res *stubs.Response) (err error) {
	res.AliveCells = calculateAliveCells(req.Params, req.World)
	return
}

func (s *GolOperations) PauseGame(req stubs.Request, res *stubs.Response) (err error) {
	isPaused = true
	return
}

func (s *GolOperations) UnPauseGame(req stubs.Request, res *stubs.Response) (err error) {
	isPaused = false
	return
}

func (s *GolOperations) ShouldQuit(req stubs.Request, res *stubs.Response) (err error) {
	shouldQuit = true
	return
}

func (s *GolOperations) ProcessGol(req stubs.Request, res *stubs.Response) (err error) {
	world = req.World
	turn = 0
	for turn < req.Params.Turns {
		worldMutex.Lock()
		if shouldQuit {
			worldMutex.Unlock()
			break
		}
		if isPaused {
			worldMutex.Unlock()
			continue
		}
		world = calculateNextState(req.Params, world)
		res.CurrentWorld = world
		turn++
		res.CompletedTurns = turn
		worldMutex.Unlock()
	}
	res.World = world
	return
}

func makeWorld(p stubs.Params) [][]byte {
	world := make([][]byte, p.ImageHeight)
	for i := range world {
		world[i] = make([]byte, p.ImageWidth)
	}
	return world
}

func calculateAliveCells(p stubs.Params, world [][]byte) []util.Cell {
	aliveCells := make([]util.Cell, 0)
	for y := 0; y < p.ImageHeight; y++ {
		for x := 0; x < p.ImageWidth; x++ {
			if world[y][x] == 255 {
				aliveCells = append(aliveCells, util.Cell{X: x, Y: y})
			}
		}
	}
	return aliveCells
}

func calculateNextState(p stubs.Params, world [][]byte) [][]byte {

	newWorld := makeWorld(p)

	for y := 0; y < p.ImageHeight; y++ {
		for x := 0; x < p.ImageWidth; x++ {
			liveNeighbor :=
				world[(y+p.ImageHeight-1)%p.ImageHeight][(x+p.ImageWidth-1)%p.ImageWidth]/255 +
					world[y][(x-1+p.ImageWidth)%p.ImageWidth]/255 +
					world[(y+1+p.ImageHeight)%p.ImageHeight][(x-1+p.ImageWidth)%p.ImageWidth]/255 +
					world[(y-1+p.ImageHeight)%p.ImageHeight][x]/255 +
					world[(y+1+p.ImageHeight)%p.ImageHeight][x]/255 +
					world[(y+1+p.ImageHeight)%p.ImageHeight][(x+1+p.ImageWidth)%p.ImageWidth]/255 +
					world[y][(x+1+p.ImageWidth)%p.ImageWidth]/255 +
					world[(y-1+p.ImageHeight)%p.ImageHeight][(x+1+p.ImageWidth)%p.ImageWidth]/255
			if world[y][x] == 255 {
				if liveNeighbor == 2 || liveNeighbor == 3 {
					newWorld[y][x] = 255
				} else {
					newWorld[y][x] = 0
				}
			}
			if world[y][x] == 0 {
				if liveNeighbor == 3 {
					newWorld[y][x] = 255
				} else {
					newWorld[y][x] = 0
				}
			}
		}
	}
	return newWorld
}

func main() {
	pAddr := flag.String("port", "8030", "Port to listen on")
	flag.Parse()
	rand.Seed(time.Now().UnixNano())
	rpc.Register(&GolOperations{})
	listener, err := net.Listen("tcp", ":"+*pAddr)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Fatal("Error closing listener:", err)
		}
	}(listener)
	rpc.Accept(listener)
}
