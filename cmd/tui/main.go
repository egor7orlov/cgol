package main

import (
	"context"
	"flag"
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"example.com/cgol/internal/game/engine/board"
	"example.com/cgol/internal/game/engine/process"
	"example.com/cgol/internal/game/engine/seed"
)

const clearScreenSeq = "\033[H\033[2J"
const cellCharsStr = "·∘•▫▪*░▒▓█"
const brdW = 150
const brdH = 50
const cellChance = 0.5
const gensInterval = 80 * time.Millisecond
const isWrap = true

type plane interface {
	Dims() (h, w int)
	GetCell(y, x int) bool
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var seedPath string
	flag.StringVar(&seedPath, "seed", "", "path to a seed file")
	flag.Parse()

	seedGen := board.EmptyBoard(brdH, brdW, isWrap)
	if seedPath != "" {
		if err := seed.ParseSeedFile(seedPath, &seedGen); err != nil {
			panic(err)
		}
	} else {
		seed.WriteRandomSeed(&seedGen, cellChance)
	}

	liveChars := []rune(cellCharsStr)
	gensHistCap := len(liveChars)

	histSnapCh := make(chan []board.Board, gensHistCap)
	go process.ProduceGens(ctx, seedGen, isWrap, gensHistCap, histSnapCh)

	ticker := time.NewTicker(gensInterval)
	defer ticker.Stop()

	for range ticker.C {
		select {
		case <-ctx.Done():
			return
		case histSnap := <-histSnapCh:
			fmt.Print(clearScreenSeq)
			fmt.Println(renderCells(histSnap, liveChars))
		default:
		}
	}
}

func renderCells[T plane](gensHist []T, cellChars []rune) string {
	if len(gensHist) == 0 {
		return ""
	}

	h, w := gensHist[0].Dims()

	if h == 0 || w == 0 {
		return ""
	}

	if len(gensHist) < len(cellChars) {
		cellChars = cellChars[len(cellChars)-len(gensHist):]
	}

	brdPrep := make([]rune, h*w)

	for i, gen := range gensHist {
		for y := range h {
			for x := range w {
				if gen.GetCell(y, x) {
					brdPrep[y*w+x] = cellChars[i]
				} else if brdPrep[y*w+x] == 0 {
					brdPrep[y*w+x] = ' '
				}
			}
		}
	}

	var sb strings.Builder

	for i, cellChar := range brdPrep {
		sb.WriteRune(cellChar)

		if (i+1)%w == 0 {
			sb.WriteRune('\n')
		}
	}

	return sb.String()
}
