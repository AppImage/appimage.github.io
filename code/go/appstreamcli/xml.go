// A small XML reader that behaves like libxml2 as far as the validator can see
// it (with XML_PARSE_NOBLANKS). It fetches nothing and limits entity expansion.

package main

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxXMLDepth        = 256
	maxEntityExpansion = 1000000
	xmlWS              = " \t\n\r"
)

type nodeKind int

const (
	elemNode nodeKind = iota
	textNode
	cdataNode
	commentNode
	piNode
)

type attribute struct{ name, value string }

type node struct {
	kind     nodeKind
	name     string
	line     int
	content  string
	parts    []string
	attrs    []attribute
	children []*node
}

func (n *node) prop(name string) (string, bool) {
	for _, a := range n.attrs {
		if a.name == name {
			return a.value, true
		}
	}
	return "", false
}

// attr is the value of an attribute, "" if it is not there.
func (n *node) attr(name string) string {
	v, _ := n.prop(name)
	return v
}

func (n *node) elements() []*node {
	var out []*node
	for _, c := range n.children {
		if c.kind == elemNode {
			out = append(out, c)
		}
	}
	return out
}

// raw is all the text in the node, like xmlNodeGetContent().
func (n *node) raw() string {
	if n.kind != elemNode {
		return n.content
	}
	var b strings.Builder
	var walk func(*node)
	walk = func(p *node) {
		for _, c := range p.children {
			switch c.kind {
			case elemNode:
				walk(c)
			case textNode, cdataNode:
				b.WriteString(c.content)
			}
		}
	}
	walk(n)
	return b.String()
}

func (n *node) value() string { return strip(n.raw()) }

func strip(s string) string { return strings.Trim(s, xmlWS) }

const nameStart = `:A-Z_a-z\x{c0}-\x{d6}\x{d8}-\x{f6}\x{f8}-\x{2ff}\x{370}-\x{37d}\x{37f}-\x{1fff}` +
	`\x{200c}-\x{200d}\x{2070}-\x{218f}\x{2c00}-\x{2fef}\x{3001}-\x{d7ff}\x{f900}-\x{fdcf}` +
	`\x{fdf0}-\x{fffd}\x{10000}-\x{effff}`

var (
	nameRe    = regexp.MustCompile(`^[` + nameStart + `][` + nameStart + `\-.0-9\x{b7}\x{300}-\x{36f}\x{203f}-\x{2040}]*`)
	charRefRe = regexp.MustCompile(`^#(x[0-9a-fA-F]+|[0-9]+);`)
	declRefRe = regexp.MustCompile(`&#(x[0-9a-fA-F]{1,8}|[0-9]{1,8});`)
	xmlDeclRe = regexp.MustCompile(`^<\?xml[ \t\n]+version[ \t\n]*=[ \t\n]*("1\.[0-9]+"|'1\.[0-9]+')` +
		`(?:[ \t\n]+encoding[ \t\n]*=[ \t\n]*("[A-Za-z][A-Za-z0-9._\-]*"|'[A-Za-z][A-Za-z0-9._\-]*'))?` +
		`(?:[ \t\n]+standalone[ \t\n]*=[ \t\n]*("(?:yes|no)"|'(?:yes|no)'))?[ \t\n]*\?>`)
	predefined = map[string]string{"lt": "<", "gt": ">", "amp": "&", "quot": `"`, "apos": "'"}
)

type xmlError string

type xmlParser struct {
	text        string
	returns     []int // where the text had a CR LF
	pos         int
	entities    map[string]string
	external    map[string]bool // declared, but never fetched
	externalDTD bool
	expanded    int
	linePos     int
	lineNo      int
}

func (p *xmlParser) lineAt(pos int) int {
	if pos >= p.linePos {
		p.lineNo += strings.Count(p.text[p.linePos:pos], "\n")
	} else {
		p.lineNo -= strings.Count(p.text[pos:p.linePos], "\n")
	}
	p.linePos = pos
	return p.lineNo
}

func (p *xmlParser) line() int { return p.lineAt(p.pos) }

// fail aborts the parse; parseXML recovers.
func (p *xmlParser) fail(format string, args ...interface{}) {
	panic(xmlError(fmt.Sprintf("Entity: line %d: parser error : ", p.line()) + fmt.Sprintf(format, args...)))
}

func (p *xmlParser) has(literal string) bool { return strings.HasPrefix(p.text[p.pos:], literal) }

func (p *xmlParser) peek() byte {
	if p.pos < len(p.text) {
		return p.text[p.pos]
	}
	return 0
}

func (p *xmlParser) skipWS() bool {
	start := p.pos
	for p.pos < len(p.text) && strings.IndexByte(xmlWS, p.text[p.pos]) >= 0 {
		p.pos++
	}
	return p.pos > start
}

func (p *xmlParser) name(message string) string {
	m := nameRe.FindString(p.text[p.pos:])
	if m == "" {
		p.fail("%s", message)
	}
	p.pos += len(m)
	return m
}

func (p *xmlParser) until(end, message string) string {
	i := strings.Index(p.text[p.pos:], end)
	if i < 0 {
		p.pos = len(p.text)
		p.fail("%s", message)
	}
	out := p.text[p.pos : p.pos+i]
	p.pos += i + len(end)
	return out
}

func (p *xmlParser) comment() *node {
	p.pos += 4
	body := p.until("-->", "Comment not terminated")
	if strings.Contains(body, "--") || strings.HasSuffix(body, "-") {
		p.fail("Double hyphen within comment")
	}
	return &node{kind: commentNode, name: "comment", line: p.line(), content: body}
}

func (p *xmlParser) pi() *node {
	p.pos += 2
	target := p.name("xmlParsePI : no target name")
	if strings.ToLower(target) == "xml" {
		p.fail("XML declaration allowed only at the start")
	}
	if !p.has("?>") && !p.skipWS() {
		p.fail("ParsePI: PI %s space expected", target)
	}
	body := p.until("?>", "PI not terminated")
	return &node{kind: piNode, name: target, line: p.line(), content: body}
}

func (p *xmlParser) quoted() string {
	q := p.peek()
	if q != '"' && q != '\'' {
		p.fail("String not started expecting ' or \"")
	}
	p.pos++
	return p.until(string(q), "Unfinished System or Public ID \" or ' expected")
}

func (p *xmlParser) doctype() {
	p.pos += 9
	p.skipWS()
	p.name("xmlParseDocTypeDecl : no DOCTYPE name !")
	p.skipWS()
	if p.has("SYSTEM") || p.has("PUBLIC") {
		public := p.has("PUBLIC")
		p.pos += 6
		p.skipWS()
		p.quoted()
		if public {
			p.skipWS()
			p.quoted()
		}
		p.externalDTD = true
		p.skipWS()
	}
	if p.has("[") {
		p.pos++
		for {
			p.skipWS()
			if p.has("]") {
				p.pos++
				break
			}
			switch {
			case p.has("<!--"):
				p.comment()
			case p.has("<?"):
				p.pi()
			case p.has("<!ENTITY"):
				p.entityDecl()
			case p.has("<!"):
				p.declaration()
			case p.has("%"):
				p.until(";", "PEReference: expecting ';'")
				p.externalDTD = true
			default:
				p.fail("xmlParseInternalSubset: error detected in Markup declaration")
			}
		}
		p.skipWS()
	}
	if !p.has(">") {
		p.fail("DOCTYPE improperly terminated")
	}
	p.pos++
}

func (p *xmlParser) declaration() {
	for {
		if p.pos >= len(p.text) {
			p.fail("Markup declaration not terminated")
		}
		c := p.text[p.pos]
		if c == '"' || c == '\'' {
			p.quoted()
			continue
		}
		p.pos++
		if c == '>' {
			return
		}
	}
}

func (p *xmlParser) requireSpace(message string) {
	if !p.skipWS() {
		p.fail("%s", message)
	}
}

func (p *xmlParser) entityDecl() {
	p.pos += 8
	p.requireSpace("Space required after '<!ENTITY'")
	parameter := p.has("%")
	if parameter {
		p.pos++
		p.requireSpace("Space required after '%'")
	}
	name := p.name("xmlParseEntityDecl: no name")
	p.requireSpace("Space required after the entity name")
	value, internal := "", false
	if c := p.peek(); c == '"' || c == '\'' {
		internal = true
		value = declRefRe.ReplaceAllStringFunc(p.quoted(), func(m string) string {
			return p.charRef(m[2 : len(m)-1])
		})
	} else if p.has("SYSTEM") || p.has("PUBLIC") {
		public := p.has("PUBLIC")
		p.pos += 6
		p.requireSpace("Space required")
		literal := p.quoted()
		if public {
			p.requireSpace("Space required")
			literal = p.quoted()
		}
		if strings.Contains(literal, "#") {
			p.fail("Fragment not allowed")
		}
		if p.skipWS() && !parameter && p.has("NDATA") {
			p.pos += 5
			p.requireSpace("Space required after 'NDATA'")
			p.name("xmlParseEntityDecl: no notation name")
		}
	} else {
		p.fail("Entity value required")
	}
	p.skipWS()
	if !p.has(">") {
		p.fail("xmlParseEntityDecl: entity %s not terminated", name)
	}
	p.pos++
	if _, known := p.entities[name]; !parameter && !known && !p.external[name] {
		if internal {
			p.entities[name] = value
		} else {
			p.external[name] = true
		}
	}
}

func isXMLChar(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r <= 0xd7ff ||
		r >= 0xe000 && r <= 0xfffd || r >= 0x10000 && r <= 0x10ffff
}

func (p *xmlParser) charRef(ref string) string {
	base := 10
	if strings.HasPrefix(ref, "x") {
		ref, base = ref[1:], 16
	}
	code, err := strconv.ParseUint(ref, base, 64)
	if err != nil || code > 0x10ffff {
		p.fail("xmlParseCharRef: invalid xmlChar value %d", 0x10ffff)
	}
	if !isXMLChar(rune(code)) {
		p.fail("xmlParseCharRef: invalid xmlChar value %d", code)
	}
	return string(rune(code))
}

// expand returns the replacement text of a general entity.
func (p *xmlParser) expand(name string, depth int) string {
	if v, ok := predefined[name]; ok {
		return v
	}
	value, ok := p.entities[name]
	if !ok {
		if p.externalDTD || p.external[name] {
			return "" // external entities are never fetched
		}
		p.fail("Entity '%s' not defined", name)
	}
	if depth > 10 {
		p.fail("Detected an entity reference loop")
	}
	if strings.IndexByte(value, '<') >= 0 {
		p.fail("Markup in the value of entity '%s' is not supported", name)
	}
	p.expanded += utf8.RuneCountInString(value)
	var b strings.Builder
	i := 0
	for {
		j := strings.IndexByte(value[i:], '&')
		if j < 0 {
			b.WriteString(value[i:])
			break
		}
		j += i
		k := strings.IndexByte(value[j:], ';')
		if k < 0 {
			p.fail("EntityRef: expecting ';'")
		}
		k += j
		b.WriteString(value[i:j])
		p.expanded += 10
		if p.expanded > maxEntityExpansion {
			p.fail("Maximum entity amplification factor exceeded")
		}
		b.WriteString(p.expand(value[j+1:k], depth+1))
		i = k + 1
	}
	if p.expanded > maxEntityExpansion {
		p.fail("Maximum entity amplification factor exceeded")
	}
	return b.String()
}

// reference reads at '&' and returns what it stands for.
func (p *xmlParser) reference() string {
	p.pos++
	if p.has("#") {
		m := charRefRe.FindStringSubmatch(p.text[p.pos:])
		if m == nil || len(m[1]) > 9 {
			p.fail("xmlParseCharRef: invalid value")
		}
		p.pos += len(m[0])
		return p.charRef(m[1])
	}
	name := p.name("xmlParseEntityRef: no name")
	if !p.has(";") {
		p.fail("EntityRef: expecting ';'")
	}
	p.pos++
	return p.expand(name, 0)
}

var attrBlanks = strings.NewReplacer("\n", " ", "\t", " ", "\r", " ")

func (p *xmlParser) attributeValue() string {
	q := p.peek()
	if q != '"' && q != '\'' {
		p.fail("AttValue: \" or ' expected")
	}
	p.pos++
	var b strings.Builder
	stop := "<&" + string(q)
	for {
		n := strings.IndexAny(p.text[p.pos:], stop)
		if n < 0 {
			n = len(p.text) - p.pos
		}
		b.WriteString(attrBlanks.Replace(p.text[p.pos : p.pos+n]))
		p.pos += n
		switch p.peek() {
		case q:
			p.pos++
			return b.String()
		case '&':
			b.WriteString(p.reference())
		case '<':
			p.fail("Unescaped '<' not allowed in attributes values")
		default:
			p.fail("AttValue: ' expected")
		}
	}
}

func (p *xmlParser) parse() *node {
	if len(p.text) > 5 && strings.HasPrefix(p.text, "<?xml") && strings.IndexByte(" \t\n", p.text[5]) >= 0 {
		m := xmlDeclRe.FindString(p.text)
		p.pos = 5
		if m == "" {
			p.fail("parsing XML declaration: '?>' expected")
		}
		p.pos = len(m)
	}
	var root *node
	for {
		p.skipWS()
		switch {
		case p.has("<!--"):
			p.comment()
		case p.has("<?"):
			p.pi()
		case root == nil && p.has("<!DOCTYPE"):
			p.doctype()
		case root == nil:
			if !p.has("<") {
				p.fail("Start tag expected, '<' not found")
			}
			root = p.elementTree()
		case p.pos < len(p.text):
			p.fail("Extra content at the end of the document")
		default:
			return root
		}
	}
}

// startTag reads at '<': the node, its name as written, the namespace prefixes
// in scope and whether it is empty.
func (p *xmlParser) startTag(namespaces map[string]bool) (*node, string, map[string]bool, bool) {
	p.pos++
	rawName := p.name("StartTag: invalid element name")
	var attrs []attribute
	seen := map[string]bool{}
	empty := false
	for {
		space := p.skipWS()
		if p.has(">") {
			break
		}
		if p.has("/>") {
			p.pos++
			empty = true
			break
		}
		if p.pos >= len(p.text) || !space {
			p.fail("Couldn't find end of Start Tag %s", rawName)
		}
		key := p.name("error parsing attribute name")
		p.skipWS()
		if !p.has("=") {
			p.fail("Specification mandates value for attribute %s", key)
		}
		p.pos++
		p.skipWS()
		value := p.attributeValue()
		if seen[key] {
			p.fail("Attribute %s redefined", key)
		}
		seen[key] = true
		attrs = append(attrs, attribute{key, value})
	}
	line := p.line()
	p.pos++
	copied := false
	for _, a := range attrs {
		if strings.HasPrefix(a.name, "xmlns:") && !namespaces[a.name[6:]] {
			if !copied {
				m := map[string]bool{}
				for k := range namespaces {
					m[k] = true
				}
				namespaces, copied = m, true
			}
			namespaces[a.name[6:]] = true
		}
	}
	local := func(name string) string {
		if i := strings.IndexByte(name, ':'); i >= 0 && i+1 < len(name) && namespaces[name[:i]] {
			return name[i+1:]
		}
		return name
	}
	n := &node{kind: elemNode, name: local(rawName), line: line}
	for _, a := range attrs {
		if a.name != "xmlns" && !strings.HasPrefix(a.name, "xmlns:") {
			n.attrs = append(n.attrs, attribute{local(a.name), a.value})
		}
	}
	return n, rawName, namespaces, empty
}

type xmlFrame struct {
	node       *node
	rawName    string
	namespaces map[string]bool
	preserve   bool // xml:space
	seenText   bool
}

func addText(parent *node, value string, line int) {
	if k := len(parent.children); k > 0 && parent.children[k-1].kind == textNode {
		last := parent.children[k-1]
		last.parts = append(last.parts, value)
		return
	}
	parent.children = append(parent.children,
		&node{kind: textNode, name: "text", line: line, parts: []string{value}})
}

func (p *xmlParser) elementTree() *node {
	root, rawName, namespaces, empty := p.startTag(map[string]bool{"xml": true})
	var stack []xmlFrame
	if !empty {
		stack = append(stack, xmlFrame{root, rawName, namespaces, root.attr("space") == "preserve", false})
	}
	for len(stack) > 0 {
		top := len(stack) - 1
		f := stack[top]
		parent := f.node
		if p.pos >= len(p.text) {
			p.fail("Premature end of data in tag %s line %d", f.rawName, parent.line)
		}
		switch p.text[p.pos] {
		case '<':
			switch {
			case p.has("</"):
				p.pos += 2
				end := p.name("xmlParseEndTag: '</' not found")
				p.skipWS()
				if end != f.rawName {
					p.fail("Opening and ending tag mismatch: %s line %d and %s", f.rawName, parent.line, end)
				}
				if !p.has(">") {
					p.fail("expected '>'")
				}
				p.pos++
				stack = stack[:top]
			case p.has("<!--"):
				parent.children = append(parent.children, p.comment())
			case p.has("<![CDATA["):
				p.pos += 9
				body := p.until("]]>", "CData section not finished")
				parent.children = append(parent.children,
					&node{kind: cdataNode, name: "cdata", line: p.line(), content: body})
			case p.has("<?"):
				parent.children = append(parent.children, p.pi())
			default:
				n, childRaw, childNS, empty := p.startTag(f.namespaces)
				parent.children = append(parent.children, n)
				if !empty {
					if len(stack) >= maxXMLDepth {
						p.fail("Excessive depth in document: 256 use XML_PARSE_HUGE option")
					}
					preserve := f.preserve
					if space, ok := n.prop("space"); ok {
						preserve = space == "preserve"
					}
					stack = append(stack, xmlFrame{n, childRaw, childNS, preserve, false})
				}
			}
		case '&':
			entity := !p.has("&#")
			value := p.reference()
			if !(entity && value == "") {
				addText(parent, value, p.line())
			}
		default:
			start := p.pos
			n := strings.IndexAny(p.text[start:], "<&")
			if n < 0 {
				n = len(p.text) - start
			}
			chunk := p.text[start : start+n]
			if strings.Contains(chunk, "]]>") {
				p.fail("Sequence ']]>' not allowed in content")
			}
			p.pos += n
			if !f.preserve && !f.seenText && strip(chunk) == "" && p.has("<") {
				// libxml2's areBlanks(), for XML_PARSE_NOBLANKS
				kids := parent.children
				if !(len(kids) == 0 && p.has("</") ||
					len(kids) > 0 && (kids[len(kids)-1].kind == textNode || kids[0].kind == textNode)) {
					continue
				}
			}
			// libxml2 hands over plain ASCII up to the first other character
			// first, and the node gets the line that this first piece ends on
			other := -1
			for i := 0; i < len(chunk); i++ {
				if c := chunk[i]; c >= 0x80 || c < 0x20 && c != '\t' && c != '\n' {
					other = i
					break
				}
			}
			end := p.pos
			if other > 0 {
				end = start + other
			}
			// and a CR ends a piece as well
			if cr := sort.SearchInts(p.returns, start+1); cr < len(p.returns) && p.returns[cr] < end {
				end = p.returns[cr]
			}
			addText(parent, chunk, p.lineAt(end))
			// like libxml2, after some kinds of text an element keeps all its blanks
			if chunk != "" && (strings.IndexByte(xmlWS, chunk[0]) >= 0 || other >= 0) {
				stack[top].seenText = true
			}
		}
	}
	return root
}

func joinText(n *node) {
	if n.parts != nil {
		n.content, n.parts = strings.Join(n.parts, ""), nil
	}
	for _, c := range n.children {
		joinText(c)
	}
}

// parseXML returns the root element, or a libxml2-like error message
// (which is empty for an empty document).
func parseXML(data []byte) (root *node, message string, ok bool) {
	if len(data) == 0 {
		return nil, "", false
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(data) {
		i := 0
		for i < len(data) {
			r, size := utf8.DecodeRune(data[i:])
			if r == utf8.RuneError && size == 1 {
				break
			}
			i += size
		}
		return nil, fmt.Sprintf("Entity: line %d: parser error : Input is not proper UTF-8, indicate encoding !",
			bytes.Count(data[:i], []byte("\n"))+1), false
	}
	text := string(data)
	var returns []int
	if strings.IndexByte(text, '\r') >= 0 {
		removed := 0
		for i := 0; i+1 < len(text); i++ {
			if text[i] == '\r' && text[i+1] == '\n' {
				returns = append(returns, i-removed)
				removed++
			}
		}
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	for i, r := range text {
		if !isXMLChar(r) {
			return nil, fmt.Sprintf("Entity: line %d: parser error : PCDATA invalid Char value %d",
				strings.Count(text[:i], "\n")+1, r), false
		}
	}
	defer func() {
		if e := recover(); e != nil {
			x, isXML := e.(xmlError)
			if !isXML {
				panic(e)
			}
			root, message, ok = nil, string(x), false
		}
	}()
	p := &xmlParser{text: text, returns: returns, entities: map[string]string{}, external: map[string]bool{}, lineNo: 1}
	root = p.parse()
	joinText(root)
	return root, "", true
}
