// Package steam reads (and writes) the few pieces of a Steam installation that
// CarryOn needs: library folders, app manifests, cached artwork and the client process.
package steam

import (
	"errors"
	"strings"
)

// Node is one entry of a Valve KeyValues ("VDF"/"ACF") text file.
// Order is preserved so a manifest can be written back the way Steam wrote it.
type Node struct {
	Key      string
	Value    string
	Children []*Node
	IsObject bool
}

// Get returns the first child with the given key (case-insensitive) or nil.
func (n *Node) Get(key string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if strings.EqualFold(c.Key, key) {
			return c
		}
	}
	return nil
}

// Str returns the string value of a child, or "".
func (n *Node) Str(key string) string {
	if c := n.Get(key); c != nil && !c.IsObject {
		return c.Value
	}
	return ""
}

// Set replaces the value of a child, adding it when missing.
func (n *Node) Set(key, value string) {
	if c := n.Get(key); c != nil {
		c.Value, c.Children, c.IsObject = value, nil, false
		return
	}
	n.Children = append(n.Children, &Node{Key: key, Value: value})
}

var errVDF = errors.New("invalid VDF")

const maxVDFDepth = 64

type vdfReader struct {
	s string
	i int
}

type tokKind int

const (
	tokEOF tokKind = iota
	tokStr
	tokOpen
	tokClose
)

func (r *vdfReader) next() (tokKind, string, error) {
	for r.i < len(r.s) {
		c := r.s[r.i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			r.i++
		case c == '/' && r.i+1 < len(r.s) && r.s[r.i+1] == '/':
			for r.i < len(r.s) && r.s[r.i] != '\n' {
				r.i++
			}
		case c == '[': // platform conditional such as [$WIN32]
			for r.i < len(r.s) && r.s[r.i] != ']' && r.s[r.i] != '\n' {
				r.i++
			}
			r.i++
		case c == '{':
			r.i++
			return tokOpen, "", nil
		case c == '}':
			r.i++
			return tokClose, "", nil
		case c == '"':
			r.i++
			var b strings.Builder
			for {
				if r.i >= len(r.s) {
					return tokEOF, "", errVDF
				}
				c = r.s[r.i]
				if c == '"' {
					r.i++
					return tokStr, b.String(), nil
				}
				if c == '\\' && r.i+1 < len(r.s) {
					r.i++
					switch r.s[r.i] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case '\\', '"':
						b.WriteByte(r.s[r.i])
					default:
						b.WriteByte('\\')
						b.WriteByte(r.s[r.i])
					}
					r.i++
					continue
				}
				b.WriteByte(c)
				r.i++
			}
		default:
			start := r.i
			for r.i < len(r.s) && !strings.ContainsRune(" \t\r\n{}\"", rune(r.s[r.i])) {
				r.i++
			}
			return tokStr, r.s[start:r.i], nil
		}
	}
	return tokEOF, "", nil
}

// ParseVDF parses a text KeyValues document. The returned node is a nameless
// container that holds the top-level entries.
func ParseVDF(text string) (*Node, error) {
	r := &vdfReader{s: strings.TrimPrefix(text, "\ufeff")}
	root := &Node{IsObject: true}
	if err := r.object(root, 0); err != nil {
		return nil, err
	}
	return root, nil
}

func (r *vdfReader) object(into *Node, depth int) error {
	if depth > maxVDFDepth {
		return errVDF
	}
	for {
		k, key, err := r.next()
		if err != nil {
			return err
		}
		switch k {
		case tokEOF:
			if depth > 0 {
				return errVDF
			}
			return nil
		case tokClose:
			if depth == 0 {
				return errVDF
			}
			return nil
		case tokOpen:
			return errVDF
		}
		k, val, err := r.next()
		if err != nil {
			return err
		}
		switch k {
		case tokStr:
			into.Children = append(into.Children, &Node{Key: key, Value: val})
		case tokOpen:
			c := &Node{Key: key, IsObject: true}
			if err := r.object(c, depth+1); err != nil {
				return err
			}
			into.Children = append(into.Children, c)
		default:
			return errVDF
		}
	}
}

var vdfEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)

// Format writes the node's children in the layout Steam itself uses.
func (n *Node) Format() string {
	var b strings.Builder
	for _, c := range n.Children {
		c.write(&b, 0)
	}
	return b.String()
}

func (n *Node) write(b *strings.Builder, depth int) {
	ind := strings.Repeat("\t", depth)
	b.WriteString(ind + `"` + vdfEscaper.Replace(n.Key) + `"`)
	if !n.IsObject {
		b.WriteString("\t\t\"" + vdfEscaper.Replace(n.Value) + "\"\n")
		return
	}
	b.WriteString("\n" + ind + "{\n")
	for _, c := range n.Children {
		c.write(b, depth+1)
	}
	b.WriteString(ind + "}\n")
}
