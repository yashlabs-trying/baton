package backend

import "fmt"

// toolSlotTracker assigns OpenAI-style tool-call slots when a provider's
// stream omits indexes or reuses ids. It is shared by the direct OpenAI backend
// and the universal provider backend so the index/id rules exist once.
type toolSlotTracker struct {
	started map[int]bool
	ids     map[int]string
	byID    map[string]int
	next    int
	last    int
}

func newToolSlotTracker() *toolSlotTracker {
	return &toolSlotTracker{started: map[int]bool{}, ids: map[int]string{}, byID: map[string]int{}, last: -1}
}

// assign returns the slot, the resolved id, and whether this is the first
// fragment for the slot. index may be nil for index-less providers.
func (t *toolSlotTracker) assign(index *int, id string) (int, string, bool) {
	idx := -1
	switch {
	case index != nil:
		idx = *index
		if id != "" {
			t.byID[id] = idx
		}
	case id != "":
		if existing, ok := t.byID[id]; ok {
			idx = existing
		} else {
			idx = t.next
			t.next++
			t.byID[id] = idx
		}
	case t.last >= 0:
		// Index-less continuation. Slots are assigned by id on the first
		// delta; never by position within the current chunk.
		idx = t.last
	default:
		idx = t.next
		t.next++
	}
	if idx >= t.next {
		t.next = idx + 1
	}
	t.last = idx
	if t.started[idx] {
		return idx, t.ids[idx], false
	}
	t.started[idx] = true
	resolved := id
	if resolved == "" {
		resolved = t.ids[idx]
	}
	if resolved == "" {
		resolved = fmt.Sprintf("call_%d", idx)
	}
	t.ids[idx] = resolved
	if id != "" {
		t.byID[id] = idx
	}
	return idx, resolved, true
}
