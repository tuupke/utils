package lifecycle

import (
	"container/list"
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rs/zerolog/log"
)

var (
	lockMut  sync.RWMutex
	sigList  map[os.Signal]*list.List
	stopWait sync.WaitGroup
	sigChan  chan os.Signal
	appCtx   context.Context
)

func init() {
	// Ensure the exit wait-group has 'something' to wait for.
	stopWait.Add(1)

	// Close the signal channel. Handles starting the actual signal handler.
	CleanupChannel(sigChan)

	// Create and register the lifecycle context.
	var c context.CancelFunc
	appCtx, c = context.WithCancel(context.Background())
	Cleanup(c)
}

// Context returns a context object managed by the lifecycle handler. Closing
// this context is part of the cleanup routine.
func Context() context.Context {
	return appCtx
}

// PanicHandler handles all registered cleanup tasks and logs the error when a
// panic occurs. Handling of errors only works when registered as a deferred function.
func PanicHandler() {
	defer func() {
		if err := recover(); err != nil && sigChan != nil {
			fmt.Println("Panic received, attempting graceful exit; Error:", err)
			defer os.Exit(1)
		}
	}()

	if err := recover(); err != nil && sigChan != nil {
		if errC, ok := err.(error); ok {
			log.Error().Stack().Err(errC).Msg("panic received, attempting graceful exit")
		} else {
			log.Error().Msgf("panic received, attempting gracefull exit; Error: %v", err)
		}

		Stop()
	}
}

// Stop attempts to stop the application while awaiting cleanup. AwaitStop returns at the same time Stop returns.
func Stop() {
	if len(sigList) > 0 {
		sigChan <- os.Interrupt
	}

	AwaitStop()
}

// AwaitStop blocks and waits for the lifecycle exit.
func AwaitStop() {
	stopWait.Wait()
}

// Cleanup registers cleanup function.
func Cleanup(cbs ...func()) {
	for _, cb := range cbs {
		ListenSignal(os.Kill, cb)
		ListenSignal(syscall.SIGQUIT, cb)
		ListenSignal(os.Interrupt, cb)
	}
}

// CleanupChannel handles closing of a channel when the application exists.
func CleanupChannel[T any](cs chan T) {
	Cleanup(func() { close(cs) })
}

func CleanupWorker[T any]() (cs chan T, wg *sync.WaitGroup) {
	cs = make(chan T, 1)
	wg = new(sync.WaitGroup)

	Cleanup(wg.Wait)
	CleanupChannel[T](cs)
	return
}

func CleanupErr(cbs ...func() error) {
	for _, cb := range cbs {
		Cleanup(func() {
			if err := cb(); err != nil {
				log.Warn().Err(err).Msg("finally callback error")
			}
		})
	}
}

// ListenSignal registers callbacks for some arbitrary signal
func ListenSignal(s os.Signal, cb func()) {
	if sigList == nil {
		sigList = make(map[os.Signal]*list.List)
		sigChan = make(chan os.Signal, 3)

		go func() {
			defer stopWait.Done()
			var s os.Signal
			var l *list.List
			var ok bool
			for {
				s, ok = <-sigChan
				if !ok {
					return
				}

				// Try and select the list, continue otherwise
				if l, ok = sigList[s]; !ok {
					continue
				}

				lockMut.RLock()
				defer lockMut.RUnlock()

				// Iterating back to front ensures the correct callback execution order; 'newest'
				// first, 'oldest' last.
				for e := l.Front(); e != nil; e = e.Prev() {
					e.Value.(func())()
				}
			}
		}()
	}

	lockMut.Lock()
	defer lockMut.Unlock()
	signalList, signalListOk := sigList[s]
	if !signalListOk {
		signal.Notify(sigChan, s)
		signalList = list.New()
		sigList[s] = signalList
	}

	// Append callback
	signalList.PushBack(cb)
}
