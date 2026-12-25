package main

import "testing"

func TestReopened(t *testing.T) {
    m := newModel([]string{"a", "b"}, nil)
    m.cursor, m.chosen = 1, "b"
    m.cache["a"] = &details{}
    m.cache["b"] = nil

    m = m.reopened()
    if m.chosen != "" || m.cursor != 1 {
        t.Errorf("got chosen %q, cursor %d", m.chosen, m.cursor)
    }
    if m.cache["a"] == nil {
        t.Error("a finished entry must stay cached")
    }
    if m.load() == nil {
        t.Error("an unfinished entry must load again")
    }
}
