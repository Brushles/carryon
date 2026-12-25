package common

import (
	"errors"
	"sync"
)

var ErrBusy = errors.New("busy")

// Gate lets one transfer run at a time in the whole program: two would fight over the same drives
// and both would count on the same free space.
type Gate struct {
	mu   sync.Mutex
	held bool
}

// Enter takes the gate, or returns false when a transfer is running.
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.held {
		return false
	}
	g.held = true
	return true
}

func (g *Gate) Leave() {
	g.mu.Lock()
	g.held = false
	g.mu.Unlock()
}
