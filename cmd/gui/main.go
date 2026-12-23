package main

import (
	"context"
	"flag"
	"math"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"

	"example.com/cgol/internal/game/engine/board"
	"example.com/cgol/internal/game/engine/process"
	"example.com/cgol/internal/game/engine/seed"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const title = "Conway's Game of Life"
const fps = 40
const winW = 1440
const winH = 720
const cellSize = 20
const brdW = winW / cellSize
const brdH = winH / cellSize
const cellChance = 0.5
const gensInterval = 100 * time.Millisecond
const gensHistCap = 10
const isWrap = true

type plane interface {
	Dims() (h, w int)
	GetCell(y, x int) bool
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	var seedPath string
	flag.StringVar(&seedPath, "seed", "", "path to a seed file")
	flag.Parse()

	seedGen := board.EmptyBoard(brdH, brdW, isWrap)
	if seedPath != "" {
		if err := seed.ParseSeedFile(seedPath, seedGen); err != nil {
			panic(err)
		}
	} else {
		seed.WriteRandomSeed(seedGen, cellChance)
	}

	rl.SetConfigFlags(rl.FlagWindowTransparent | rl.FlagWindowUndecorated)
	rl.InitWindow(winW, winH, title)
	rl.SetTargetFPS(fps)
	defer rl.CloseWindow()
	defer cancel()

	histSnapCh := make(chan []board.Board, gensHistCap)
	currHistSnap := []board.Board{seedGen}
	var currHistSnapMu sync.Mutex

	go process.ProduceGens(ctx, seedGen, isWrap, gensHistCap, histSnapCh)
	go consumeHistSnaps(ctx, gensInterval, histSnapCh, &currHistSnap, &currHistSnapMu)

	for !rl.WindowShouldClose() {
		select {
		case <-ctx.Done():
			return
		default:
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Blank)

		currHistSnapMu.Lock()
		drawHistSnap(currHistSnap)
		currHistSnapMu.Unlock()

		rl.EndDrawing()
	}
}

func consumeHistSnaps[T plane](
	ctx context.Context,
	interval time.Duration,
	histSnapSrcCh <-chan []T,
	histSnapDest *[]T,
	histSnapDestMu *sync.Mutex,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		select {
		case <-ctx.Done():
			return
		case histSnap, ok := <-histSnapSrcCh:
			if !ok {
				return
			}
			histSnapDestMu.Lock()
			*histSnapDest = histSnap
			histSnapDestMu.Unlock()
		default:
		}
	}
}

func drawHistSnap[T plane](gens []T) {
	if len(gens) == 0 {
		return
	}

	h, w := gens[0].Dims()
	if h == 0 || w == 0 {
		return
	}

	takenCellsFlat := make([]bool, h*w)

	for i, gen := range slices.Backward(gens) {
		realI := len(gens) - 1 - i

		for y := range h {
			for x := range w {
				cell := gen.GetCell(y, x)
				cellIdx := y*w + x

				if cell && !takenCellsFlat[cellIdx] {
					baseColor := rl.Gray
					if realI == 0 {
						baseColor = rl.Pink
					}
					rl.DrawCircle(
						cellSize*int32(x)+cellSize/2,
						cellSize*int32(y)+cellSize/2,
						cellSize/float32((realI+1)*2),
						rl.ColorAlpha(baseColor, float32(math.Pow(0.9, float64(realI)))),
					)
					takenCellsFlat[cellIdx] = true
				}
			}
		}
	}
}
