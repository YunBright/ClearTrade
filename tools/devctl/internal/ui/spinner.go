package ui

import (
	"fmt"
	"os"
	"time"
)

// Spinner is a tiny ASCII spinner used while we wait for docker
// compose to report services healthy. It writes to stderr and stops on
// Stop().
type Spinner struct {
	frames  []rune
	stop    chan struct{}
	done    chan struct{}
	message string
}

// NewSpinner returns a new Spinner with the given message.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		frames:  []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		message: message,
	}
}

// Start runs the spinner in a goroutine. Call Stop() to terminate.
func (s *Spinner) Start() {
	go func() {
		defer close(s.done)
		i := 0
		tick := time.NewTicker(80 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-s.stop:
				// clear the line
				_, _ = fmt.Fprint(os.Stderr, "\r\033[2K")
				return
			case <-tick.C:
				_, _ = fmt.Fprintf(os.Stderr, "\r%c %s", s.frames[i%len(s.frames)], s.message)
				i++
			}
		}
	}()
}

// Stop halts the spinner. Blocks until the goroutine has exited.
func (s *Spinner) Stop() {
	close(s.stop)
	<-s.done
}
