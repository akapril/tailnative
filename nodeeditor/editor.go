// Package nodeeditor edits small directed networks on a fixed grid.
// Keep an Editor on the UI thread. Snapshots are independent of the editor.
package nodeeditor

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/akapril/tailnative/dragdrop"
	"github.com/akapril/tailnative/graph"
)

// Document is the persistable state. Slots maps stable node IDs to zero-based
// row-major cell indices. A nil map requests initial network order.
type Document struct {
	Network graph.Network
	Slots   map[string]int
}

func (d Document) clone() Document {
	d.Network.Nodes = slices.Clone(d.Network.Nodes)
	d.Network.Edges = slices.Clone(d.Network.Edges)
	d.Slots = maps.Clone(d.Slots)
	return d
}

type state struct {
	doc      Document
	selected string
}

type Editor struct {
	current    state
	cols, rows int
	hover      int
	undo, redo []state
}

// New accepts a grid with one to graph.MaxNodes cells. If provided, positions
// must describe every node exactly once with no overlapping cells.
func New(doc Document, cols, rows int) (*Editor, error) {
	if err := doc.Network.Validate(); err != nil {
		return nil, err
	}
	if cols < 1 || rows < 1 || cols > graph.MaxNodes/rows || len(doc.Network.Nodes) > cols*rows {
		return nil, errors.New("nodeeditor: invalid grid dimensions or capacity")
	}
	doc = doc.clone()
	if doc.Slots == nil {
		doc.Slots = make(map[string]int)
		for i, n := range doc.Network.Nodes {
			doc.Slots[n.ID] = i
		}
	}
	bad := errors.New("nodeeditor: invalid cell assignment")
	if len(doc.Slots) != len(doc.Network.Nodes) {
		return nil, bad
	}
	used := make([]bool, cols*rows)
	for _, n := range doc.Network.Nodes {
		k, ok := doc.Slots[n.ID]
		if !ok || k < 0 || k >= len(used) || used[k] {
			return nil, bad
		}
		used[k] = true
	}
	e := &Editor{current: state{doc: doc}, cols: cols, rows: rows, hover: -1}
	if len(doc.Network.Nodes) > 0 {
		e.current.selected = doc.Network.Nodes[0].ID
	}
	return e, nil
}

func (e *Editor) Snapshot() Document { return e.current.doc.clone() }
func (e *Editor) Selected() string   { return e.current.selected }
func (e *Editor) CanUndo() bool      { return len(e.undo) > 0 }
func (e *Editor) CanRedo() bool      { return len(e.redo) > 0 }

func (e *Editor) Select(id string) bool {
	if _, ok := e.current.doc.Slots[id]; !ok {
		return false
	}
	e.current.selected = id
	e.hover = -1
	return true
}

// Published documents are immutable internally. Save one undo entry per
// successful command, including removals with incident edge cleanup.
func (e *Editor) commit(next Document, id string) bool {
	if next.Network.Validate() != nil {
		return false
	}
	if len(e.undo) == 32 {
		e.undo = e.undo[1:]
	}
	e.undo = append(e.undo, e.current)
	e.redo = nil
	e.current = state{next, id}
	e.hover = -1
	return true
}

func (e *Editor) Undo() bool { return e.restore(&e.undo, &e.redo) }
func (e *Editor) Redo() bool { return e.restore(&e.redo, &e.undo) }
func (e *Editor) restore(from, to *[]state) bool {
	i := len(*from) - 1
	if i < 0 {
		return false
	}
	*to = append(*to, e.current)
	e.current = (*from)[i]
	*from = (*from)[:i]
	e.hover = -1
	return true
}

// Add fills the first vacant cell and selects the new node.
func (e *Editor) Add(n graph.Node) bool {
	d := e.Snapshot()
	if _, ok := d.Slots[n.ID]; ok || len(d.Slots) == e.cols*e.rows {
		return false
	}
	occupied := make([]bool, e.cols*e.rows)
	for _, slot := range d.Slots {
		occupied[slot] = true
	}
	d.Slots[n.ID] = slices.Index(occupied, false)
	d.Network.Nodes = append(d.Network.Nodes, n)
	return e.commit(d, n.ID)
}

func (e *Editor) Rename(id, label string) bool {
	d := e.Snapshot()
	label = strings.TrimSpace(label)
	for i, n := range d.Network.Nodes {
		if n.ID == id && n.Label != label {
			d.Network.Nodes[i].Label = label
			return e.commit(d, e.Selected())
		}
	}
	return false
}

func (e *Editor) Remove(id string) bool {
	d := e.Snapshot()
	if _, ok := d.Slots[id]; !ok {
		return false
	}
	delete(d.Slots, id)
	d.Network.Nodes = slices.DeleteFunc(d.Network.Nodes, func(n graph.Node) bool { return n.ID == id })
	d.Network.Edges = slices.DeleteFunc(d.Network.Edges, func(l graph.Edge) bool { return l.From == id || l.To == id })
	sel := e.Selected()
	if sel == id {
		sel = ""
		if len(d.Network.Nodes) > 0 {
			sel = d.Network.Nodes[0].ID
		}
	}
	return e.commit(d, sel)
}

func (e *Editor) Connect(from, to string) bool {
	d := e.Snapshot()
	d.Network.Edges = append(d.Network.Edges, graph.Edge{From: from, To: to})
	return e.commit(d, e.Selected())
}

func (e *Editor) Disconnect(from, to string) bool {
	d := e.Snapshot()
	i := slices.Index(d.Network.Edges, graph.Edge{From: from, To: to})
	if i < 0 {
		return false
	}
	d.Network.Edges = slices.Delete(d.Network.Edges, i, i+1)
	return e.commit(d, e.Selected())
}

func (e *Editor) canMove(id string, slot int) bool {
	old, ok := e.current.doc.Slots[id]
	return ok && old != slot && slot >= 0 && slot < e.cols*e.rows
}

// Move exchanges cells when the target is occupied.
func (e *Editor) Move(id string, slot int) bool {
	if !e.canMove(id, slot) {
		return false
	}
	d := e.Snapshot()
	for other, pos := range d.Slots {
		if pos == slot {
			d.Slots[other] = d.Slots[id]
			break
		}
	}
	d.Slots[id] = slot
	return e.commit(d, id)
}

func (e *Editor) decode(value string) (string, int) {
	p, ok := dragdrop.Decode(value)
	slot, err := strconv.Atoi(p.Target)
	if !ok || err != nil || p.Target != strconv.Itoa(slot) || !e.canMove(p.Source, slot) {
		return "", -1
	}
	return p.Source, slot
}

// Hover previews a drop without changing the document or history.
func (e *Editor) Hover(value string) bool {
	_, slot := e.decode(value)
	changed := slot != e.hover
	e.hover = slot
	return changed
}

// Drop revalidates the source and destination against the current document.
func (e *Editor) Drop(value string) bool {
	e.hover = -1
	id, slot := e.decode(value)
	return e.Move(id, slot)
}
