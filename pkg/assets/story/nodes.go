// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"fmt"
	"io"
)

// Network contains the compiled rules up to the start of the database table.
// Node and adaptor IDs are one-based indices into their respective tables.
type Network struct {
	Tables    *Tables
	Nodes     []Node
	Adaptors  []Adaptor
	BytesRead int64
}

type NodeKind byte

const (
	NodeFact NodeKind = iota + 1
	NodeEvent
	NodeDivQuery
	NodeAnd
	NodeNotAnd
	NodeComparison
	NodeRule
	NodeQuery
)

type Node struct {
	Kind         NodeKind
	ID, Database uint32
	Name         string
	Arity        byte
	Edges        []Edge
	Inputs       []Input
	Comparison   *Comparison
	Rule         *Rule
}

type Edge struct {
	Target uint32
	Side   uint32 // 0 for unary inputs, 1 for left, 2 for right
	Goal   uint32
}

type Input struct {
	Parent, Adaptor uint32
	Metadata        [17]byte
}

type Comparison struct {
	Columns  [2]byte
	Operands [2]Value
	Operator uint32
}

type Rule struct {
	Actions   []Action
	Variables []Argument
	Line      uint32
}

type Action struct {
	Name      string
	Arguments []Argument
	Negate    bool
	Goal      int32
}

type Argument struct {
	Variable  bool
	Value     Value
	Flags     [3]byte
	Slot      byte
	SlotFlags [2]byte
}

// Value preserves numeric payloads as raw bits.
type Value struct {
	Type uint32
	Bits uint32
	Text string
	Null bool
}

type Adaptor struct {
	ID         uint32
	Constants  []Constant
	Projection []byte
	Remap      []Mapping
}

type Constant struct {
	Column byte
	Value  Value
}

type Mapping struct {
	From, To byte
}

// DecodeNetwork reads the story tables, nodes and input adaptors in order.
// It leaves r positioned at the database count.
func DecodeNetwork(r io.Reader) (*Network, error) {
	tables, err := DecodeTables(r)
	if err != nil {
		return nil, err
	}

	d := networkReader{r: reader{r: r, offset: tables.BytesRead, cipher: tables.Header.Cipher}}
	net := &Network{Tables: tables}

	count := d.count()
	if d.err != nil {
		return nil, fmt.Errorf("node count: %w", d.err)
	}

	for i := range count {
		n := d.node()
		if d.err != nil {
			return nil, fmt.Errorf("node %d: %w", i+1, d.err)
		}

		if n.ID != i+1 {
			return nil, fmt.Errorf("node %d: unexpected ID %d", i+1, n.ID)
		}

		net.Nodes = append(net.Nodes, n)
	}

	count = d.count()
	if d.err != nil {
		return nil, fmt.Errorf("adaptor count: %w", d.err)
	}

	for i := range count {
		a := d.adaptor()
		if d.err != nil {
			return nil, fmt.Errorf("adaptor %d: %w", i+1, d.err)
		}

		if a.ID != i+1 {
			return nil, fmt.Errorf("adaptor %d: unexpected ID %d", i+1, a.ID)
		}

		net.Adaptors = append(net.Adaptors, a)
	}

	if err := net.validateLinks(); err != nil {
		return nil, err
	}

	net.BytesRead = d.r.offset

	return net, nil
}

func (net *Network) validateLinks() error {
	for _, n := range net.Nodes {
		for _, input := range n.Inputs {
			if input.Parent == 0 || input.Parent > uint32(len(net.Nodes)) {
				return fmt.Errorf("node %d: invalid parent %d", n.ID, input.Parent)
			}

			if input.Adaptor == 0 || input.Adaptor > uint32(len(net.Adaptors)) {
				return fmt.Errorf("node %d: invalid adaptor %d", n.ID, input.Adaptor)
			}
		}

		// Queries have no outgoing records, so only check the forward links.
		for _, e := range n.Edges {
			if e.Target == 0 || e.Target > uint32(len(net.Nodes)) {
				return fmt.Errorf("node %d: invalid target %d", n.ID, e.Target)
			}

			inputs := net.Nodes[e.Target-1].Inputs
			switch {
			case len(inputs) == 1 && e.Side == 0 && inputs[0].Parent == n.ID:
			case len(inputs) == 2 && (e.Side == 1 || e.Side == 2) && inputs[e.Side-1].Parent == n.ID:
			default:
				return fmt.Errorf("node %d: mismatched input %d on node %d", n.ID, e.Side, e.Target)
			}
		}
	}

	return nil
}

// Records have no length prefix. Stop consuming bytes at the first failure.
type networkReader struct {
	r   reader
	err error
}

func (d *networkReader) byte() (v byte) {
	if d.err == nil {
		v, d.err = d.r.u8()
	}

	return v
}

func (d *networkReader) word() (v uint32) {
	if d.err == nil {
		v, d.err = d.r.u32()
	}

	return v
}

func (d *networkReader) text() (s string) {
	if d.err == nil {
		s, d.err = d.r.string()
	}

	return s
}

func (d *networkReader) bytes(buf []byte) {
	if d.err == nil {
		d.err = d.r.bytes(buf)
	}
}

func (d *networkReader) count() uint32 {
	n := d.word()
	if d.err == nil && n > maxTableRecords {
		d.err = fmt.Errorf("%w: %d", ErrTooManyRecords, n)
		return 0
	}

	return n
}

func (d *networkReader) node() Node {
	n := Node{Kind: NodeKind(d.byte()), ID: d.word(), Database: d.word(), Name: d.text()}
	if n.Name != "" {
		n.Arity = d.byte()
	}

	switch n.Kind {
	case NodeFact, NodeEvent:
		for remaining := d.count(); remaining > 0 && d.err == nil; remaining-- {
			n.Edges = append(n.Edges, d.edge())
		}
	case NodeDivQuery, NodeQuery:
	case NodeAnd, NodeNotAnd, NodeComparison, NodeRule:
		if edge := d.edge(); edge != (Edge{}) {
			n.Edges = []Edge{edge}
		}

		arity := 1
		if n.Kind == NodeAnd || n.Kind == NodeNotAnd {
			arity = 2
		}

		// Each field is stored for both parents before the next field.
		n.Inputs = make([]Input, arity)
		for i := range n.Inputs {
			n.Inputs[i].Parent = d.word()
		}

		for i := range n.Inputs {
			n.Inputs[i].Adaptor = d.word()
		}

		for i := range n.Inputs {
			d.bytes(n.Inputs[i].Metadata[:])
		}

		if n.Kind == NodeComparison {
			c := &Comparison{}
			d.bytes(c.Columns[:])
			c.Operands = [2]Value{d.value(), d.value()}
			c.Operator = d.word()
			n.Comparison = c
		}

		if n.Kind == NodeRule {
			rule := &Rule{Actions: d.actions()}
			rule.Variables = d.arguments()
			rule.Line = d.word()
			n.Rule = rule
		}
	default:
		if d.err == nil {
			d.err = fmt.Errorf("unknown node kind %d", n.Kind)
		}
	}

	return n
}

func (d *networkReader) edge() Edge {
	return Edge{Target: d.word(), Side: d.word(), Goal: d.word()}
}

func (d *networkReader) actions() []Action {
	var actions []Action
	for remaining := d.count(); remaining > 0 && d.err == nil; remaining-- {
		actions = append(actions, d.action())
	}

	return actions
}

func (d *networkReader) action() Action {
	a := Action{Name: d.text()}
	// An unnamed action contains just a signed goal reference.
	if a.Name != "" {
		if d.byte() != 0 {
			a.Arguments = d.arguments()
		}

		a.Negate = d.byte() != 0
	}

	a.Goal = int32(d.word())

	return a
}

func (d *networkReader) arguments() []Argument {
	args := make([]Argument, d.byte())
	for i := range args {
		a := &args[i]
		a.Variable = d.byte() != 0
		a.Value = d.value()
		d.bytes(a.Flags[:])

		if a.Variable {
			a.Slot = d.byte()
			d.bytes(a.SlotFlags[:])
		}
	}

	return args
}

func (d *networkReader) value() Value {
	if tag := d.byte(); tag != '0' && d.err == nil {
		d.err = fmt.Errorf("unknown value tag %#x", tag)
		return Value{}
	}

	v := Value{Type: d.word()}
	switch v.Type {
	case 0:
	case 1, 2:
		v.Bits = d.word()
	case 3:
		v.Null = d.byte() == 0
		if !v.Null {
			v.Text = d.text()
		}
	default:
		v.Text = d.text()
	}

	return v
}

func (d *networkReader) adaptor() Adaptor {
	a := Adaptor{ID: d.word()}

	a.Constants = make([]Constant, d.byte())
	for i := range a.Constants {
		a.Constants[i] = Constant{Column: d.byte(), Value: d.value()}
	}

	a.Projection = make([]byte, d.byte())
	d.bytes(a.Projection)

	a.Remap = make([]Mapping, d.byte())
	for i := range a.Remap {
		a.Remap[i] = Mapping{From: d.byte(), To: d.byte()}
	}

	return a
}
