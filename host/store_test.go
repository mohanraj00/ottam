package host

import "slices"

// These methods give the records of the store in memory to the tests.

func (m *Memory) all(kind Kind) [][]byte {
	_, records, _ := m.Read(ctx, kind)
	out := [][]byte{}
	for _, r := range records {
		out = append(out, r.Bytes)
	}
	return out
}

func (m *Memory) Passes() ([]Pass, error) { return Passes(ctx, m) }
func (m *Memory) Effects() [][]byte       { return m.all(KindEffect) }
func (m *Memory) Deliveries() [][]byte    { return m.all(KindDelivery) }
func (m *Memory) Keys() [][]byte          { return m.all(KindKey) }

func (m *Memory) Queued(sequence int) ([]byte, bool, error) {
	return m.Get(ctx, Ref{KindEvent, sequence, 1})
}

// part gives the bytes of the first record of a kind in a transition.
func (t Transition) part(kind Kind) []byte {
	at := slices.IndexFunc(t.Put, func(r Record) bool { return r.Kind == kind })
	if at < 0 {
		return nil
	}
	return t.Put[at].Bytes
}
