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
	maxXMLErrors       = 100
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
	nameRe     = regexp.MustCompile(`^[` + nameStart + `][` + nameStart + `\-.0-9\x{b7}\x{300}-\x{36f}\x{203f}-\x{2040}]*`)
	declRefRe  = regexp.MustCompile(`&#(x[0-9a-fA-F]{1,8}|[0-9]{1,8});`)
	predefined = map[string]string{"lt": "<", "gt": ">", "amp": "&", "quot": `"`, "apos": "'"}
)

type xmlError string

type pendingError struct {
	pos     int
	message string
}

type xmlParser struct {
	text        string
	source      string        // as it was, for error messages
	pending     *pendingError // a bad character, not reported yet
	errors      strings.Builder
	count       int
	failed      bool  // one of them is more than a warning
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

// context is the line and caret libxml2 prints below a message.
func (p *xmlParser) context(pos int) string {
	data := p.source
	at := func(i int) byte {
		if i < len(data) {
			return data[i]
		}
		return 0
	}
	eol := func(i int) bool { return at(i) == '\n' || at(i) == '\r' }
	i := pos
	for i > 0 && eol(i) {
		i--
	}
	for n := 0; n < 80 && i > 0 && !eol(i); n++ {
		i--
	}
	if eol(i) {
		i++
	}
	end := i
	for at(end) != 0 && !eol(end) && end-i < 80 {
		end++
	}
	content := ""
	if end > i {
		content = data[i:end]
	}
	width := pos - i
	if width > 79 {
		width = 79
	}
	if width > len(content) {
		width = len(content)
	}
	if width < 0 {
		width = 0
	}
	pad := []byte(content[:width])
	for k := range pad {
		if pad[k] != '\t' {
			pad[k] = ' '
		}
	}
	return content + "\n" + string(pad) + "^\n"
}

func (p *xmlParser) addError(message string, pos int, kind string) {
	entry := fmt.Sprintf("Entity: line %d: parser %s : %s\n%s", p.lineAt(pos), kind, message, p.context(pos))
	p.failed = p.failed || kind == "error"
	if p.count+1 >= maxXMLErrors && !p.failed {
		return
	}
	p.errors.WriteString(entry)
	p.count++
	if p.count >= maxXMLErrors {
		panic(xmlError(p.errors.String()))
	}
}

func (p *xmlParser) flush(pos int) {
	// a NUL ends the document and is told first; other characters are only met
	// once the parser gets past them
	if p.pending != nil && (pos > p.pending.pos || pos == p.pending.pos &&
		(pos == len(p.text) || strings.HasPrefix(p.pending.message, "Input is not"))) {
		bad := *p.pending
		p.pending = nil
		p.addError(bad.message, bad.pos, "error")
	}
}

// reportAt notes an error that libxml2 reads on after.
func (p *xmlParser) reportAt(pos int, format string, args ...interface{}) {
	p.flush(pos)
	p.addError(fmt.Sprintf(format, args...), pos, "error")
}

func (p *xmlParser) report(format string, args ...interface{}) { p.reportAt(p.pos, format, args...) }

func (p *xmlParser) warn(format string, args ...interface{}) {
	p.flush(p.pos)
	p.addError(fmt.Sprintf(format, args...), p.pos, "warning")
}

// fail aborts the parse; parseXML recovers.
func (p *xmlParser) fail(format string, args ...interface{}) {
	p.report(format, args...)
	panic(xmlError(p.errors.String()))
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

// cut is the first n bytes.
func cut(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// unterminated: the rest of the document belongs to something that does not end.
func (p *xmlParser) unterminated(format string, args ...interface{}) {
	p.pos = len(p.text)
	p.report(format, args...)
}

func (p *xmlParser) comment() *node {
	p.pos += 4
	i := strings.Index(p.text[p.pos:], "-->")
	if i < 0 {
		p.unterminated("Comment not terminated")
		return &node{kind: commentNode, name: "comment", line: p.line()}
	}
	body := p.text[p.pos : p.pos+i]
	dashes := strings.Index(body, "--")
	if dashes < 0 && strings.HasSuffix(body, "-") {
		dashes = len(body) - 1
	}
	if dashes >= 0 {
		p.reportAt(p.pos+dashes, "Double hyphen within comment: <!--%s", cut(body[:dashes], 50))
	}
	p.pos += i + 3
	return &node{kind: commentNode, name: "comment", line: p.line(), content: body}
}

func (p *xmlParser) pi() *node {
	p.pos += 2
	target := p.name("xmlParsePI : no target name")
	if strings.ToLower(target) == "xml" {
		p.report("XML declaration allowed only at the start of the document")
	}
	if !p.has("?>") && !p.skipWS() {
		p.fail("ParsePI: PI %s space expected", target)
	}
	i := strings.Index(p.text[p.pos:], "?>")
	if i < 0 {
		p.unterminated("ParsePI: PI %s never end ...", target)
		return &node{kind: piNode, name: target, line: p.line()}
	}
	body := p.text[p.pos : p.pos+i]
	p.pos += i + 2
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

var (
	hexDigitsRe = regexp.MustCompile(`^[0-9a-fA-F]*`)
	decDigitsRe = regexp.MustCompile(`^[0-9]*`)
)

// reference reads at '&' and returns what it stands for, "" after an error.
func (p *xmlParser) reference() string {
	p.pos++
	if p.has("#") {
		hex := p.has("#x")
		base, digits, kind := 10, decDigitsRe, "decimal"
		if hex {
			base, digits, kind = 16, hexDigitsRe, "hexadecimal"
			p.pos += 2
		} else {
			p.pos++
		}
		number := digits.FindString(p.text[p.pos:])
		p.pos += len(number)
		code := uint64(0)
		if number != "" && p.has(";") {
			p.pos++
			code = 0x110000
			if len(number) < 9 {
				code, _ = strconv.ParseUint(number, base, 64)
			}
		} else {
			p.report("CharRef: invalid %s value", kind)
		}
		c := rune(0)
		if code <= 0x10ffff {
			c = rune(code)
		}
		if !isXMLChar(c) {
			if code > 0x10ffff {
				code = 0x10ffff
			}
			p.report("xmlParseCharRef: invalid xmlChar value %d", code)
			return ""
		}
		return string(c)
	}
	name := nameRe.FindString(p.text[p.pos:])
	if name == "" {
		p.report("xmlParseEntityRef: no name")
		return ""
	}
	p.pos += len(name)
	if !p.has(";") {
		p.report("EntityRef: expecting ';'")
		return ""
	}
	p.pos++
	_, isPredefined := predefined[name]
	_, declared := p.entities[name]
	if !isPredefined && !declared && !p.external[name] && !p.externalDTD {
		p.report("Entity '%s' not defined", name)
		return ""
	}
	return p.expand(name, 0)
}

var attrBlanks = strings.NewReplacer("\n", " ", "\t", " ", "\r", " ")

// attributeValue returns false when there is no value to be had.
func (p *xmlParser) attributeValue() (string, bool) {
	q := p.peek()
	if q != '"' && q != '\'' {
		p.report("AttValue: \" or ' expected")
		return "", false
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
			return b.String(), true
		case '&':
			b.WriteString(p.reference())
		case '<':
			p.report("Unescaped '<' not allowed in attributes values")
			return "", false
		default:
			p.report("AttValue: ' expected")
			return "", false
		}
	}
}

var (
	declVersionRe  = regexp.MustCompile(`^[0-9.]*`)
	declEncodingRe = regexp.MustCompile(`^[A-Za-z0-9._\-]*`)
	declWordRe     = regexp.MustCompile(`^[a-z]*`)
)

// declaredValue reads the quoted value of a part of the XML declaration.
func (p *xmlParser) declaredValue(what *regexp.Regexp) (string, bool) {
	p.skipWS()
	if !p.has("=") {
		p.report("expected '='")
		return "", false
	}
	p.pos++
	p.skipWS()
	q := p.peek()
	if q != '"' && q != '\'' {
		p.report("String not started expecting ' or \"")
		return "", false
	}
	p.pos++
	value := what.FindString(p.text[p.pos:])
	p.pos += len(value)
	if p.peek() != q {
		p.report("String not closed expecting \" or '")
		return "", false
	}
	p.pos++
	return value, true
}

func (p *xmlParser) blankHere() bool {
	c := p.peek()
	return c == ' ' || c == '\t' || c == '\n'
}

// xmlDeclaration is xmlParseXMLDecl()
func (p *xmlParser) xmlDeclaration() {
	p.pos = 5
	p.skipWS()
	version, ok := "", false
	if p.has("version") {
		p.pos += 7
		version, ok = p.declaredValue(declVersionRe)
	}
	if !ok {
		p.report("Malformed declaration expecting version")
	} else if !strings.HasPrefix(version, "1.") {
		p.report("Unsupported version '%s'", version)
	}
	if !p.blankHere() {
		if p.has("?>") {
			p.pos += 2
			return
		}
		p.report("Blank needed here")
	}
	p.skipWS()
	if p.has("encoding") {
		p.pos += 8
		encoding, ok := p.declaredValue(declEncodingRe)
		if ok && !encodingsRe.MatchString(encoding) {
			p.fail("Unsupported encoding %s", encoding)
		}
		if ok && !p.has("?>") && !p.blankHere() {
			p.report("Blank needed here")
		}
	}
	p.skipWS()
	if p.has("standalone") {
		p.pos += 10
		if value, ok := p.declaredValue(declWordRe); ok && value != "yes" && value != "no" {
			p.report("standalone accepts only 'yes' or 'no'")
		}
	}
	p.skipWS()
	if p.has("?>") {
		p.pos += 2
		return
	}
	p.report("parsing XML declaration: '?>' expected")
	if end := strings.IndexByte(p.text[p.pos:], '>'); end >= 0 {
		p.pos += end + 1
	} else {
		p.pos = len(p.text)
	}
}

func (p *xmlParser) parse() *node {
	if len(p.text) > 5 && strings.HasPrefix(p.text, "<?xml") && strings.IndexByte(" \t\n", p.text[5]) >= 0 {
		p.xmlDeclaration()
	}
	var root *node
	done := false
	for {
		p.skipWS()
		switch {
		case p.has("<!--"):
			p.comment()
		case p.has("<?"):
			p.pi()
		case !done && p.has("<!DOCTYPE"):
			p.doctype()
		case !done:
			if !p.has("<") {
				// that is all libxml2 says, whatever else is wrong with the bytes
				p.pending = nil
				p.fail("Start tag expected, '<' not found")
			}
			root = p.elementTree()
			done = true
		default:
			if p.pos < len(p.text) {
				p.report("Extra content at the end of the document")
			}
			p.flush(len(p.text) + 1)
			if p.failed {
				panic(xmlError(p.errors.String()))
			}
			return root
		}
	}
}

// startTag reads at '<': the node, its name as written, the namespace prefixes
// in scope and whether it is empty. The node is nil for a tag that is given up.
func (p *xmlParser) startTag(namespaces map[string]bool) (*node, string, map[string]bool, bool) {
	p.pos++
	rawName := nameRe.FindString(p.text[p.pos:])
	if rawName == "" {
		p.report("StartTag: invalid element name")
		return nil, "", nil, false
	}
	p.pos += len(rawName)
	start := p.line()
	var attrs []attribute
	seen := map[string]bool{}
	empty := false
	p.skipWS()
	// a control character ends the tag, as for libxml2
	for p.pos < len(p.text) && !p.has(">") && !p.has("/>") &&
		(p.source[p.pos] >= ' ' || p.source[p.pos] == '\t' || p.source[p.pos] == '\n') {
		if key := nameRe.FindString(p.text[p.pos:]); key == "" {
			p.report("error parsing attribute name")
		} else {
			p.pos += len(key)
			p.skipWS()
			if !p.has("=") {
				p.report("Specification mandates value for attribute %s", key)
			} else {
				p.pos++
				p.skipWS()
				value, ok := p.attributeValue()
				if key == "xml:lang" && value != "" && !isLanguageID(value) {
					p.warn("Malformed value for xml:lang : %s", value)
				}
				if ok {
					if seen[key] {
						p.report("Attribute %s redefined", key)
					} else {
						seen[key] = true
						attrs = append(attrs, attribute{key, value})
					}
				}
			}
		}
		if p.has(">") || p.has("/>") {
			break
		}
		if !p.skipWS() {
			if p.pos < len(p.text) {
				p.report("attributes construct error")
			}
			break
		}
	}
	switch {
	case p.has(">"):
	case p.has("/>"):
		p.pos++
		empty = true
	default:
		p.report("Couldn't find end of Start Tag %s line %d", rawName, start)
		return nil, "", nil, false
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
	if root == nil {
		return nil
	}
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
				end := nameRe.FindString(p.text[p.pos:])
				p.pos += len(end)
				p.skipWS()
				if p.has(">") {
					p.pos++
				} else {
					p.report("expected '>'")
				}
				if end != f.rawName {
					if end == "" {
						end = "unparsable"
					}
					p.report("Opening and ending tag mismatch: %s line %d and %s", f.rawName, parent.line, end)
				}
				stack = stack[:top]
			case p.has("<!--"):
				parent.children = append(parent.children, p.comment())
			case p.has("<![CDATA["):
				p.pos += 9
				i := strings.Index(p.text[p.pos:], "]]>")
				if i < 0 {
					// libxml2 holds back the last two characters
					rest := []rune(p.text[p.pos:])
					if len(rest) > 2 {
						rest = rest[:len(rest)-2]
					} else {
						rest = nil
					}
					p.unterminated("CData section not finished\n%s", cut(string(rest), 50))
					continue
				}
				body := p.text[p.pos : p.pos+i]
				p.pos += i + 3
				parent.children = append(parent.children,
					&node{kind: cdataNode, name: "cdata", line: p.line(), content: body})
			case p.has("<?"):
				parent.children = append(parent.children, p.pi())
			default:
				n, childRaw, childNS, empty := p.startTag(f.namespaces)
				if n == nil {
					continue
				}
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
			if !(value == "" && (entity || p.failed)) {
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
				p.report("Sequence ']]>' not allowed in content")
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
			// and a CR ends a piece as well, unless the piece starts with such a
			// character: that goes another way, which reads across line ends
			if cr := sort.SearchInts(p.returns, start+1); other != 0 && cr < len(p.returns) && p.returns[cr] < end {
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

var (
	privateLanguageRe = regexp.MustCompile(`^[iIxX]-`)
	lettersRe         = regexp.MustCompile(`^[A-Za-z]+$`)
	languageRe        = regexp.MustCompile(`^(?:[A-Za-z]{4,8}|[A-Za-z]{2,3}(?:-.*)?)$`)
	// extlang, script, region, variant in that order; what follows a variant is free
	subtagRes = []*regexp.Regexp{regexp.MustCompile(`^[A-Za-z]{3}$`), regexp.MustCompile(`^[A-Za-z]{4}$`),
		regexp.MustCompile(`^(?:[A-Za-z]{2}|[0-9]{3})$`), regexp.MustCompile(`^[A-Za-z]{5,8}$`)}
)

// isLanguageID is xmlCheckLanguageID(): what libxml2 warns about in xml:lang.
func isLanguageID(value string) bool {
	if privateLanguageRe.MatchString(value) {
		return lettersRe.MatchString(value[2:])
	}
	if !languageRe.MatchString(value) {
		return false
	}
	at := 0
	for _, part := range strings.Split(value, "-")[1:] {
		for at < len(subtagRes) && !subtagRes[at].MatchString(part) {
			at++
		}
		if at == len(subtagRes) {
			return false
		}
		if at == len(subtagRes)-1 {
			return true
		}
		at++
	}
	return true
}

// what libxml2 can convert from, more or less
var encodingsRe = regexp.MustCompile(`(?i)^(?:utf-?(8|16|32)([bl]e)?|ucs-?[24]|iso-?8859-?[0-9]{1,2}|` +
	`iso-2022-jp|(us-)?ascii|latin[0-9]|(windows|cp)-?[0-9]{3,4}|euc-?(jp|kr|cn|tw)|shift[-_]?jis|` +
	`gb2312|gbk|gb18030|big5(-hkscs)?|koi8-?[ru]|tis-620|ibm-?[0-9]{3,4}|mac(intosh|roman))$`)

// badChar finds the first byte that is not the start of an XML character.
func badChar(text string) (pos int, code rune, encoding bool) {
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && size == 1 {
			return i, 0, true
		}
		if !isXMLChar(r) {
			return i, r, false
		}
		i += size
	}
	return -1, 0, false
}

// parseXML returns the root element, or a libxml2-like error message
// (which is empty for an empty document).
func parseXML(data []byte) (root *node, message string, ok bool) {
	if len(data) == 0 {
		return nil, "", false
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
	// appstream has libxml2 read everything as UTF-8, whatever it declares
	if bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.HasPrefix(data, []byte{0xfe, 0xff}) {
		source := string(data)
		if i := strings.IndexByte(source, 0); i >= 0 {
			source = source[:i]
		}
		(&xmlParser{text: source, source: source, lineNo: 1}).fail("Start tag expected, '<' not found")
	}
	text := string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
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
	source := text
	var pending *pendingError
	if pos, code, encoding := badChar(text); pos >= 0 {
		switch {
		case encoding:
			end := pos + 4
			if end > len(text) {
				end = len(text)
			}
			var found []string
			for _, b := range []byte(text[pos:end]) {
				found = append(found, fmt.Sprintf("0x%02X", b))
			}
			pending = &pendingError{pos, "Input is not proper UTF-8, indicate encoding !\nBytes: " +
				strings.Join(found, " ")}
		case code == 0:
			pending = &pendingError{pos, "Char 0x0 out of allowed range"}
			source, text = text[:pos], text[:pos]
		default:
			pending = &pendingError{pos, fmt.Sprintf("PCDATA invalid Char value %d", code)}
		}
		// read on, with every byte in its place
		clean := []byte(text)
		for i := 0; i < len(clean); {
			r, size := utf8.DecodeRune(clean[i:])
			if r == utf8.RuneError && size == 1 || !isXMLChar(r) {
				for k := 0; k < size; k++ {
					clean[i+k] = '?'
				}
			}
			i += size
		}
		text = string(clean)
	}
	p := &xmlParser{text: text, source: source, pending: pending, returns: returns,
		entities: map[string]string{}, external: map[string]bool{}, lineNo: 1}
	root = p.parse()
	joinText(root)
	return root, "", true
}
