package host

import (
	"context"
	"sync"

	"github.com/mohanraj00/ottam/core"
)

// The mark of a store with a seal (SPEC.md, SL-11).

// MarkPlace is the place for the mark of one store, outside the store and outside each copy of it. The application gives it.
// Each host of the store uses the same place. storetest.RunMark has its contract tests.
type MarkPlace interface {
	// Mark gives the mark that the place has. The second result is false when Keep did not give it a mark before. If the place
	// cannot tell this, for example because it is locked, Mark gives an error.
	Mark(ctx context.Context) (core.Mark, bool, error)
	// Keep keeps the mark. After a result with no error, the mark is there also after a stop of the process. If the place has a
	// mark and the new one is older (core.Mark.Before), Keep changes nothing and gives no error. The comparison and the write
	// are one step, also for two hosts at the same time.
	Keep(ctx context.Context, mark core.Mark) error
}

// MemoryMark is a MarkPlace in memory, for a test or for a store in memory. Its zero value has no mark.
type MemoryMark struct {
	lock sync.Mutex
	mark *core.Mark
}

// Mark gives the mark.
func (m *MemoryMark) Mark(ctx context.Context) (core.Mark, bool, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	if err := ctx.Err(); err != nil || m.mark == nil {
		return core.Mark{}, false, err
	}
	return *m.mark, true, nil
}

// Keep keeps the mark, if it is not older than the mark that is there.
func (m *MemoryMark) Keep(ctx context.Context, mark core.Mark) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if m.mark == nil || !mark.Before(*m.mark) {
		m.mark = &mark
	}
	return nil
}
