// What AppStream reads of a component, as far as the checks look at it.

package main

import "strings"

const descMaxDepth = 4

const asciiSpace = " \t\n\v\f\r"

func hasText(s string) bool { return strings.Trim(s, asciiSpace) != "" }

// hasInlineContent tells whether the text AppStream keeps of a paragraph or
// item contains anything.
func hasInlineContent(n *node, depth int) bool {
	for _, c := range n.children {
		switch c.kind {
		case textNode, cdataNode:
			if hasText(c.content) {
				return true
			}
		case elemNode:
			if depth >= descMaxDepth {
				if hasText(c.raw()) {
					return true
				}
			} else if c.name == "em" || c.name == "code" || hasInlineContent(c, depth+1) {
				return true
			}
		}
	}
	return false
}

func hasBlockContent(n *node) bool {
	switch n.name {
	case "p":
		return hasInlineContent(n, 1)
	case "heading":
		return hasText(n.raw())
	case "ul", "ol":
		for _, li := range n.elements() {
			if li.name == "li" && hasInlineContent(li, 1) {
				return true
			}
		}
	}
	return false
}

func loadMetainfoDescription(n *node, table map[string]bool) {
	count := map[string]int{}
	for _, c := range n.elements() {
		switch c.name {
		case "p", "heading":
			if lang := langMatch(c); lang != "" {
				add := 0
				if hasBlockContent(c) {
					add = 1
				}
				count[lang] += add
			}
		case "ul", "ol":
			for _, li := range c.elements() {
				if li.name != "li" {
					continue
				}
				if lang := langMatch(li); lang != "" && hasInlineContent(li, 1) {
					count[lang]++
				}
			}
		}
	}
	untranslated := count["C"]
	for lang, k := range count {
		if k < 3 && k < untranslated {
			continue
		}
		table[lang] = k > 0
	}
}

type component struct {
	kind           string
	merge          bool
	priority       int64
	id             *string
	name, summary  string
	description    map[string]bool // "C"/"en" -> is there any text
	icons          []string
	homepage       string
	categories     []string
	provided       map[string]bool
	extends        int
	launchables    map[string][]string
	projectGroup   string
	projectLicense string
	captions       []string
	versions       []string // "" where there is none
	contentRatings int
	suggested      []string
	languages      int
}

func kindOf(n *node) string {
	kind, ok := n.prop("type")
	switch {
	case !ok:
		return "generic"
	case kind == "desktop":
		return "desktop-application"
	case componentKinds[kind]:
		return kind
	}
	return "unknown"
}

func newComponent(root *node, style string) *component {
	priority, ok := root.prop("priority")
	if !ok {
		priority = "0"
	}
	merge := root.attr("merge")
	c := &component{
		kind:        kindOf(root),
		merge:       merge == "replace" || merge == "append" || merge == "remove-component",
		description: map[string]bool{},
		provided:    map[string]bool{},
		launchables: map[string][]string{},
	}
	c.priority, _ = strtoll(priority)
	for _, n := range root.elements() {
		c.load(n, style)
	}
	return c
}

func (c *component) provide(kind, item string) {
	if item != "" {
		c.provided[kind] = true
	}
}

func (c *component) load(n *node, style string) {
	switch n.name {
	case "id":
		v := n.value()
		c.id = &v
		if style == "metainfo" && c.kind == "generic" {
			c.kind = kindOf(n)
		}
	case "name":
		if langMatch(n) == "C" {
			c.name = n.value()
		}
	case "summary":
		if langMatch(n) == "C" {
			c.summary = n.value()
		}
	case "description":
		if style == "metainfo" {
			loadMetainfoDescription(n, c.description)
		} else if lang := langMatch(n); lang != "" {
			found := false
			for _, e := range n.elements() {
				found = found || hasBlockContent(e)
			}
			c.description[lang] = found
		}
	case "icon":
		c.icons = append(c.icons, n.attr("type"))
	case "url":
		if n.attr("type") == "homepage" {
			c.homepage = n.value()
		}
	case "categories":
		for _, e := range n.elements() {
			if e.name == "category" {
				c.categories = append(c.categories, e.value())
			}
		}
	case "mimetypes":
		for _, e := range n.elements() {
			if e.name == "mimetype" {
				c.provide("mediatype", e.value())
			}
		}
	case "provides":
		for _, e := range n.elements() {
			kind := ""
			switch e.name {
			case "firmware":
				switch e.attr("type") {
				case "runtime":
					kind = "firmware:runtime"
				case "flashed":
					kind = "firmware:flashed"
				}
			case "dbus":
				switch e.attr("type") {
				case "system":
					kind = "dbus:system"
				case "user", "session":
					kind = "dbus:user"
				}
			case "id", "mediatype", "library", "binary", "font", "modalias", "python3":
				kind = e.name
			}
			if kind != "" {
				c.provide(kind, e.value())
			}
		}
	case "screenshots":
		for _, e := range n.elements() {
			if e.name != "screenshot" {
				continue
			}
			caption := ""
			for _, cap := range e.elements() {
				if cap.name == "caption" && langMatch(cap) == "C" {
					caption = cap.value()
				}
			}
			c.captions = append(c.captions, caption)
		}
	case "project_license":
		c.projectLicense = n.value()
	case "project_group":
		c.projectGroup = n.value()
	case "releases":
		c.versions = nil
		if n.attr("type") != "external" {
			c.loadReleases(n)
		}
	case "extends":
		c.extends++
	case "languages":
		for _, e := range n.elements() {
			if e.name == "lang" {
				c.languages++
			}
		}
	case "launchable":
		if kind := n.attr("type"); launchableKinds[kind] {
			c.launchables[kind] = append(c.launchables[kind], n.value())
		}
	case "suggests":
		kind, ok := n.prop("type")
		if ok && kind != "upstream" && kind != "heuristic" {
			return
		}
		if !ok {
			kind = "upstream"
		}
		for _, e := range n.elements() {
			if e.name == "id" {
				c.suggested = append(c.suggested, kind)
				return
			}
		}
	case "content_rating":
		c.contentRatings++
	}
}

func (c *component) loadReleases(n *node) {
	for _, e := range n.elements() {
		if e.name == "release" {
			c.versions = append(c.versions, e.attr("version"))
		}
	}
}
