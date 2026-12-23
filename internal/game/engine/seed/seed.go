package seed

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
)

type Plane interface {
	Dims() (h, w int)
	GetCell(y, x int) bool
}

type PlaneManager interface {
	Plane
	SetCell(y, x int, v bool)
}

func WriteRandomSeed(dst PlaneManager, cellChance float32) {
	h, w := dst.Dims()

	for y := range h {
		for x := range w {
			dst.SetCell(y, x, rand.Float32() < cellChance)
		}
	}
}

func WriteSeedFile(seedPath string, src Plane) error {
	var brdStrBuilder strings.Builder

	h, w := src.Dims()

	for y := range h {
		for x := range w {
			if src.GetCell(y, x) {
				brdStrBuilder.WriteRune('1')
			} else {
				brdStrBuilder.WriteRune('0')
			}
		}

		if y != h-1 {
			brdStrBuilder.WriteRune('\n')
		}
	}

	err := os.WriteFile(seedPath, []byte(brdStrBuilder.String()), 0644)
	if err != nil {
		return err
	}

	return nil
}

func ParseSeedFile(seedPath string, dst PlaneManager) error {
	h, w := dst.Dims()

	if h <= 0 {
		return fmt.Errorf("destination board doesn't have any rows")
	}

	seedBytes, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}
	seedLines := strings.Split(string(seedBytes), "\n")

	var wg sync.WaitGroup

	for y, l := range seedLines {
		if y >= h {
			break
		}

		wg.Go(func() {
			for x, c := range l {
				if x >= w {
					break
				}

				dst.SetCell(y, x, c == '1')
			}
		})

	}

	wg.Wait()

	return nil
}
