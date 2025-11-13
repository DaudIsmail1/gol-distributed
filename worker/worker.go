package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/rpc"
	"time"

	"uk.ac.bris.cs/gameoflife/stubs"
)

type WorkerProcessGol struct{}

func (s *WorkerProcessGol) Worker(req stubs.Request, res *stubs.Response) (err error) {
	newWorld := calculateNextState(req.Params, req.World, req.StartY, req.EndY)
	res.World = newWorld
	return
}

func makeWorld(p stubs.Params) [][]byte {
	world := make([][]byte, p.ImageHeight)
	for i := range world {
		world[i] = make([]byte, p.ImageWidth)
	}
	return world
}

func calculateNextState(p stubs.Params, world [][]byte, startY, endY int) [][]byte {

	newWorld := make([][]byte, endY-startY)

	for y := startY; y < endY; y++ {
		newRow := make([]byte, p.ImageWidth)
		for x := 0; x < p.ImageWidth; x++ {
			liveNeighbor :=
				world[(y+p.ImageHeight-1)%p.ImageHeight][(x+p.ImageWidth-1)%p.ImageWidth]/255 +
					world[(y+p.ImageHeight-1)%p.ImageHeight][x]/255 +
					world[(y+p.ImageHeight-1)%p.ImageHeight][(x+1+p.ImageWidth)%p.ImageWidth]/255 +
					world[y][(x-1+p.ImageWidth)%p.ImageWidth]/255 +
					world[y][(x+1)%p.ImageWidth]/255 +
					world[(y+1)%p.ImageHeight][(x-1+p.ImageWidth)%p.ImageWidth]/255 +
					world[(y+1)%p.ImageHeight][x]/255 +
					world[(y+1)%p.ImageHeight][(x+1)%p.ImageWidth]/255
			if world[y][x] == 255 {
				if liveNeighbor == 2 || liveNeighbor == 3 {
					newRow[x] = 255
				} else {
					newRow[x] = 0
				}
			}
			if world[y][x] == 0 {
				if liveNeighbor == 3 {
					newRow[x] = 255
				} else {
					newRow[x] = 0
				}
			}
		}
		newWorld[y-startY] = newRow
	}
	return newWorld
}

func main() {
	pAddr := flag.String("port", "8031", "Port to listen on")
	flag.Parse()
	rand.Seed(time.Now().UnixNano())
	rpc.Register(&WorkerProcessGol{})
	listener, err := net.Listen("tcp", ":"+*pAddr)
	if err != nil {
		log.Fatal("Error starting broker:", err)
	}
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Fatal("Error closing listener:", err)
		}
	}(listener)
	fmt.Println("Listening on port", *pAddr)
	rpc.Accept(listener)
}
