// SPDX-License-Identifier: GPL-3.0-only

// Package bmg decodes the form and control declarations in dat/flat.cmp.
package bmg

import (
	"bytes"
	"fmt"
	"image"
	"strconv"
	"text/scanner"

	"grono.dev/opendivine/pkg/assets/nsound"
)

type Cell struct{ List, Index int }

// A control belongs to its enclosing form, not to the sprite it displays.
// IDs are local to the parent; -1 means no custom ID or click callback.
type Control struct {
	Kind, Name                           string
	ID                                   int
	Pos                                  image.Point
	Area                                 image.Rectangle
	Normal, Highlight, Pressed, Disabled Cell
	Click                                nsound.Key
	Tooltip                              uint32
	Shift, XSpacing, YSpacing, InterX    int
	AutoHide                             bool
	Children                             []*Control
}

func (c *Control) Child(kind string, id int) *Control {
	if c != nil {
		for _, child := range c.Children {
			if child.Kind == kind && child.ID == id {
				return child
			}
		}
	}

	return nil
}

type parser struct {
	src   scanner.Scanner
	token string
	err   error
}

func (p *parser) fail(msg string) {
	if p.err == nil {
		p.err = fmt.Errorf("bmg:%d:%d: %s", p.src.Line, p.src.Column, msg)
	}
}

func (p *parser) next() string {
	prev := p.token
	// BMG uses braces for comments, including commented-out controls.
	for p.src.Scan() == '{' {
		for p.src.Peek() != '}' {
			if p.src.Next() == scanner.EOF {
				p.fail("unterminated comment")
				return prev
			}
		}

		p.src.Next()
	}

	p.token = p.src.TokenText()

	return prev
}

func (p *parser) take(s string) bool {
	if p.token != s {
		return false
	}

	p.next()

	return true
}

func (p *parser) expect(s string) {
	if !p.take(s) {
		p.fail(fmt.Sprintf("expected %q, got %q", s, p.token))
	}
}

func (p *parser) name() string {
	s, err := strconv.Unquote(p.next())
	if err != nil {
		p.fail("expected quoted name")
	}

	return s
}

func (p *parser) number() int {
	negative := p.take("-")

	n, err := strconv.Atoi(p.next())
	if err != nil {
		p.fail("expected integer")
	}

	if negative {
		return -n
	}

	return n
}

func (p *parser) point() image.Point {
	p.expect("(")
	x := p.number()
	p.expect(",")
	y := p.number()
	p.expect(")")

	return image.Pt(x, y)
}

func (p *parser) cell() Cell {
	p.take("image") // omitted by clipbutton
	p.expect("list")
	list := p.number()
	p.expect("index")

	return Cell{List: list, Index: p.number()}
}

func (p *parser) sound() nsound.Key {
	p.expect("(")
	domain := nsound.Domain(p.number())
	p.expect(",")
	object := p.number()
	p.expect(",")
	variant := p.number()
	p.expect(",")
	event := nsound.Event(p.number())
	p.expect(")")

	if domain != nsound.UI || variant != 0 {
		return nsound.Key{}
	}

	return nsound.Key{Domain: domain, Object: object, Event: event}
}

func (p *parser) control() *Control {
	c := &Control{Kind: p.next(), ID: -1}
	for p.err == nil && p.token != "" {
		switch p.next() {
		case "begin":
			c.Children = append(c.Children, p.control())
		case "end":
			p.expect(c.Kind)

			if p.take("position") {
				if p.token == "primary" || p.token == "secondary" {
					p.next()
				}

				c.Pos = p.point()
			}

			return c
		case "name":
			c.Name = p.name()
		case "id":
			c.ID = p.number()
		case "normal":
			c.Normal = p.cell()
		case "pressed":
			c.Pressed = p.cell()
		case "highlight":
			c.Highlight = p.cell()
		case "disabledlook":
			c.Disabled = p.cell()
		case "clicksound":
			c.Click = p.sound()
		case "tooltip":
			c.Tooltip = uint32(p.number())
		case "shift":
			c.Shift = p.number()
		case "xspacing":
			c.XSpacing = p.number()
		case "yspacing":
			c.YSpacing = p.number()
		case "interx":
			c.InterX = p.number()
		case "autohide":
			c.AutoHide = true
		case "area":
			c.Area.Min = p.point()
			p.expect("-")
			c.Area.Max = p.point()
		}
	}

	p.fail("unclosed " + c.Kind)

	return c
}

// Decode keeps declarations in file order within each named root.
// Root names precede begin; child names are attributes inside their block.
// Positions follow end and are relative to the parent.
func Decode(data []byte) (map[string]*Control, error) {
	var p parser
	p.src.Init(bytes.NewReader(data))
	p.src.Mode = scanner.ScanIdents | scanner.ScanStrings | scanner.ScanInts
	p.src.Error = func(_ *scanner.Scanner, msg string) { p.fail(msg) }
	p.next()

	forms := make(map[string]*Control)

	for p.token != "" && p.err == nil {
		var name string
		if p.take("name") {
			name = p.name()
		}

		p.expect("begin")
		c := p.control()
		c.Name = name
		forms[name] = c
	}

	if p.err != nil {
		return nil, p.err
	}

	return forms, nil
}
