package process

import (
	"context"

	"example.com/cgol/pkg/common"
)

type nextGener[T nextGener[T]] interface {
	NextGen(bool) T
}

func ProduceGens[T nextGener[T]](
	ctx context.Context,
	seedBoard T,
	isWrapBoard bool,
	gensHistCap int,
	histSnapCh chan<- []T,
) {
	defer close(histSnapCh)

	histQueue := common.NewBoundedQueue[T](gensHistCap)
	histQueue.Add(seedBoard)
	histSnapCh <- histQueue.All()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			lastGen, ok := histQueue.Last()
			if !ok {
				panic("history has no generations to derive the next one")
			}

			histQueue.Add(lastGen.NextGen(isWrapBoard))

			select {
			case <-ctx.Done():
				return
			case histSnapCh <- histQueue.All():
			}
		}
	}
}
