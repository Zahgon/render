package render

import "sync"

// rwLock represents an interface for sync.RWMutex.
type rwLock interface {
	Lock()
	Unlock()
	RLock()
	RUnlock()
}

var (
	// Ensure our interface is correct.
	_ rwLock = &sync.RWMutex{}
	_ rwLock = emptyLock{}
)

// emptyLock is a noop RWLock implementation.
type emptyLock struct{}

func (emptyLock) Lock()    { _ = "STUB: not implemented"; return }
func (emptyLock) Unlock()  { _ = "STUB: not implemented"; return }
func (emptyLock) RLock()   { _ = "STUB: not implemented"; return }
func (emptyLock) RUnlock() { _ = "STUB: not implemented"; return }
