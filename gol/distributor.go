package gol

import (
	"fmt"
	"net/rpc"
	"time"

	"uk.ac.bris.cs/gameoflife/stubs"
	"uk.ac.bris.cs/gameoflife/util"
)

type distributorChannels struct {
	events     chan<- Event
	ioCommand  chan<- ioCommand
	ioIdle     <-chan bool
	ioFilename chan<- string
	ioOutput   chan<- uint8
	ioInput    <-chan uint8
}

func makeWorld(p Params) [][]byte {
	world := make([][]byte, p.ImageHeight)
	for i := range world {
		world[i] = make([]byte, p.ImageWidth)
	}
	return world
}

func returnWorld(p Params, c distributorChannels, world [][]byte) {
	for y := 0; y < p.ImageHeight; y++ {
		for x := 0; x < p.ImageWidth; x++ {
			c.ioOutput <- world[y][x]
		}
	}
}

// distributor divides the work between workers and interacts with other goroutines.
func distributor(p Params, c distributorChannels, keyPresses <-chan rune) {

	isPaused := false
	c.ioCommand <- ioInput
	c.ioFilename <- fmt.Sprintf("%dx%d", p.ImageWidth, p.ImageHeight)

	// TODO: Create a 2D slice to store the world.
	world := makeWorld(p)
	for y := 0; y < p.ImageHeight; y++ {
		for x := 0; x < p.ImageWidth; x++ {
			world[y][x] = <-c.ioInput
		}
	}

	c.events <- StateChange{0, Executing}

	// TODO: Execute all turns of the Game of Life.
	client, _ := rpc.Dial("tcp", "127.0.0.1:8030")
	defer client.Close()
	request := stubs.Request{
		World: world,
		Params: stubs.Params{
			Turns:       p.Turns,
			Threads:     p.Threads,
			ImageHeight: p.ImageHeight,
			ImageWidth:  p.ImageWidth,
		},
		StartY: 0,
		EndY:   p.ImageHeight,
	}
	response1 := new(stubs.Response)
	loopMore := true
	ticker := time.NewTicker(time.Second * 2)
	processCall := client.Go(stubs.ProcessGol, request, &response1, nil)

	tickerResponse := new(stubs.Response)
	for loopMore {
		select {
		case <-processCall.Done:
			loopMore = false
		case <-ticker.C:
			client.Call(stubs.CurrentState, request, &tickerResponse)
			c.events <- AliveCellsCount{tickerResponse.CompletedTurns, len(calculateAliveCells(p, tickerResponse.CurrentWorld))}
		case key := <-keyPresses:
			if key == 's' {
				sResponse := new(stubs.Response)
				client.Call(stubs.CurrentState, request, &sResponse)
				c.ioCommand <- ioOutput
				filename := fmt.Sprintf("%dx%dx%d", p.ImageWidth, p.ImageHeight, sResponse.CompletedTurns)
				c.ioFilename <- filename
				returnWorld(p, c, sResponse.CurrentWorld)
				c.ioCommand <- ioCheckIdle
				<-c.ioIdle
				c.events <- ImageOutputComplete{sResponse.CompletedTurns, filename}
			}
			if key == 'p' {
				if isPaused {
					pResponse := new(stubs.Response)
					client.Call(stubs.CurrentState, request, &pResponse)
					client.Call(stubs.UnpauseGame, request, &pResponse)
					isPaused = false
					c.events <- StateChange{pResponse.CompletedTurns, Executing}
				} else {
					upResponse := new(stubs.Response)
					client.Call(stubs.CurrentState, request, &upResponse)
					client.Call(stubs.PauseGame, request, &upResponse)
					isPaused = true
					c.events <- StateChange{upResponse.CompletedTurns, Paused}
				}
			}
			if key == 'q' {
				qResponse := new(stubs.Response)
				client.Call(stubs.CurrentState, request, &qResponse)
				c.ioCommand <- ioOutput
				filename := fmt.Sprintf("%dx%dx%d", p.ImageWidth, p.ImageHeight, qResponse.CompletedTurns)
				c.ioFilename <- filename
				returnWorld(p, c, qResponse.CurrentWorld)
				c.ioCommand <- ioCheckIdle
				<-c.ioIdle
				c.events <- StateChange{qResponse.CompletedTurns, Quitting}
			}
			if key == 'k' {
				kResponse := new(stubs.Response)
				client.Call(stubs.CurrentState, request, &kResponse)
				c.ioCommand <- ioOutput
				filename := fmt.Sprintf("%dx%dx%d", p.ImageWidth, p.ImageHeight, kResponse.CompletedTurns)
				c.ioFilename <- filename
				returnWorld(p, c, world)
				c.ioCommand <- ioCheckIdle
				<-c.ioIdle
				c.events <- ImageOutputComplete{kResponse.CompletedTurns, filename}
				client.Call(stubs.ShouldQuit, request, &kResponse)
			}
		}
	}

	world = response1.World

	// TODO: Report the final state using FinalTurnCompleteEvent.
	c.events <- FinalTurnComplete{p.Turns, calculateAliveCells(p, world)}
	c.ioCommand <- ioOutput
	c.ioFilename <- fmt.Sprintf("%vx%vx%v", p.ImageWidth, p.ImageHeight, p.Turns)
	for y := 0; y < p.ImageHeight; y++ {
		for x := 0; x < p.ImageWidth; x++ {
			c.ioOutput <- world[y][x]
		}
	}

	// Make sure that the Io has finished any output before exiting.
	c.ioCommand <- ioCheckIdle
	<-c.ioIdle

	c.events <- StateChange{response1.CompletedTurns, Quitting}

	// Close the channel to stop the SDL goroutine gracefully. Removing may cause deadlock.
	close(c.events)
}

func calculateAliveCells(p Params, world [][]byte) []util.Cell {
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
