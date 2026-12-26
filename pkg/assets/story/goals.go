// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"fmt"
	"io"
)

// Story contains the compiled network and its saved facts and goals.
type Story struct {
	Network       *Network
	Databases     []Database
	Goals         []Goal
	GlobalActions []Action
	BytesRead     int64
}

// Database holds the stored facts for a relation, not its derived indexes.
type Database struct {
	ID          uint32
	ColumnTypes []uint32
	Rows        [][]Value
}

// Goal groups rules by the goal ID on their incoming edges.
// State and Flags are the raw bytes saved by Osiris.
type Goal struct {
	ID                uint32
	Name              string
	State             byte
	Parents, Children []uint32
	Flags             byte
	Init, Exit        []Action
}

// Decode reads a compiled story through the global action list.
func Decode(r io.Reader) (*Story, error) {
	net, err := DecodeNetwork(r)
	if err != nil {
		return nil, err
	}

	d := networkReader{r: reader{r: r, offset: net.BytesRead, cipher: net.Tables.Header.Cipher}}
	s := &Story{Network: net}

	databases := d.count()
	if d.err != nil {
		return nil, fmt.Errorf("database count: %w", d.err)
	}

	for i := range databases {
		db := d.database()
		if d.err != nil {
			return nil, fmt.Errorf("database %d: %w", i+1, d.err)
		}

		if db.ID != i+1 {
			return nil, fmt.Errorf("database %d: unexpected ID %d", i+1, db.ID)
		}

		s.Databases = append(s.Databases, db)
	}

	goals := d.count()
	if d.err != nil {
		return nil, fmt.Errorf("goal count: %w", d.err)
	}

	for i := range goals {
		g := Goal{ID: d.word(), Name: d.text(), State: d.byte()}
		g.Parents = d.goalRefs(goals)
		g.Children = d.goalRefs(goals)
		g.Flags = d.byte()
		g.Init = d.actions()

		g.Exit = d.actions()
		if d.err != nil {
			return nil, fmt.Errorf("goal %d: %w", i+1, d.err)
		}

		if g.ID != i+1 {
			return nil, fmt.Errorf("goal %d: unexpected ID %d", i+1, g.ID)
		}

		s.Goals = append(s.Goals, g)
	}

	s.GlobalActions = d.actions()
	if d.err != nil {
		return nil, fmt.Errorf("global actions: %w", d.err)
	}

	for _, n := range net.Nodes {
		if n.Database > databases {
			return nil, fmt.Errorf("node %d: invalid database %d", n.ID, n.Database)
		}

		for _, e := range n.Edges {
			if e.Goal > goals {
				return nil, fmt.Errorf("node %d: invalid goal %d", n.ID, e.Goal)
			}
		}
	}

	s.BytesRead = d.r.offset

	return s, nil
}

func (d *networkReader) database() Database {
	db := Database{ID: d.word()}

	db.ColumnTypes = make([]uint32, d.byte())
	for i := range db.ColumnTypes {
		db.ColumnTypes[i] = d.word()
	}

	for i := range d.count() {
		arity := d.byte()
		if d.err != nil {
			break
		}

		if int(arity) != len(db.ColumnTypes) {
			d.err = fmt.Errorf("row %d: got %d columns, want %d", i, arity, len(db.ColumnTypes))
			break
		}

		row := make([]Value, arity)
		for j, typ := range db.ColumnTypes {
			row[j] = d.value()
			if d.err != nil {
				return db
			}

			if row[j].Type != typ {
				d.err = fmt.Errorf("row %d column %d: got type %d, want %d", i, j, row[j].Type, typ)
				return db
			}
		}

		db.Rows = append(db.Rows, row)
	}

	return db
}

func (d *networkReader) goalRefs(goals uint32) []uint32 {
	var refs []uint32

	for range d.count() {
		id := d.word()
		if d.err != nil {
			break
		}

		if id == 0 || id > goals {
			d.err = fmt.Errorf("invalid goal reference %d", id)
			break
		}

		refs = append(refs, id)
	}

	return refs
}
