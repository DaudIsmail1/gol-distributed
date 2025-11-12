package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/rpc"
	"strconv"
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
	worldMutex.Lock()
	res.CurrentWorld = world
	res.CompletedTurns = turn
	worldMutex.Unlock()
	return
}
func (s *GolOperations) AliveCells(req stubs.Request, res *stubs.Response) (err error) {
	res.AliveCells = calculateAliveCells(req.Params, world)
	return
}

func (s *GolOperations) PauseGame(req stubs.Request, res *stubs.Response) (err error) {
	isPaused = true
	return
}

func (s *GolOperations) UnpauseGame(req stubs.Request, res *stubs.Response) (err error) {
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
	threads := 4

	var clients [4]*rpc.Client
	var responses [4]*stubs.Response

	for turn < req.Params.Turns {
		if isPaused {
			continue
		}
		out := make([]chan *rpc.Call, 4)
		for i := 0; i < threads; i++ {
			out[i] = make(chan *rpc.Call, 4)
			responses[i] = new(stubs.Response)
		}
		for n := range clients {
			request := stubs.Request{
				World: world,
				Params: stubs.Params{
					Turns:       req.Params.Turns,
					Threads:     threads,
					ImageWidth:  req.Params.ImageWidth,
					ImageHeight: req.Params.ImageHeight,
				},
				StartY: n * (req.Params.ImageHeight / threads),
				EndY:   (n + 1) * (req.Params.ImageHeight / threads),
			}
			clients[n], err = rpc.Dial("tcp", "127.0.0.1:803"+strconv.Itoa(n+1))
			if err != nil {
				fmt.Println("Error dialing:", err)
			}
			clients[n].Go(stubs.Worker, request, &responses[n], out[n])
		}
		newWorld := make([][]byte, 0, req.Params.ImageHeight)
		for i := 0; i < threads; i++ {
			<-out[i]
			part := responses[i].World
			newWorld = append(newWorld, part...)
		}

		worldMutex.Lock()
		world = newWorld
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
