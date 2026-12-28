// Unknown names are ignored, but one that looks like a slip of the pen for a
// name that belongs in the same place gets a note ("name-possibly-misspelled")
// which never changes the exit status. With both names lowercased and "-" and
// "_" removed, the unknown name U looks like the known name K if U and K are
// equal, or K has at least 5 characters and one edit (a character added,
// removed, replaced, or two neighbours swapped) makes it U, or K has at least 10
// characters and two edits do.

package main

import (
	"sort"
	"strings"
)

type place struct {
	children []string
	// attribute: known values, or nil for any value
	attrs map[string][]string
}

type values = map[string][]string

func keys(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var (
	markup = []string{"em", "code"}
	lang   = values{"lang": nil}
	// element: known text values
	textValues = map[string][]string{}
	schema     = map[string]place{}
)

func words(s string) []string { return strings.Fields(s) }

func init() {
	compare := keys(compareKinds)
	items := keys(relationItems)
	var oars []string
	for k := range oarsData {
		oars = append(oars, k)
	}
	sort.Strings(oars)
	schema = map[string]place{
		"components": {words("component"),
			values{"version": nil, "origin": nil, "architecture": nil, "media_baseurl": nil}},
		"component": {words("id pkgname source_pkgname name summary description metadata_license " +
			"project_license project_group developer developer_name compulsory_for_desktop releases " +
			"provides requires recommends supports replaces extends screenshots url icon categories " +
			"keywords mimetypes mimetype launchable bundle translation suggests custom content_rating " +
			"agreement reviews name_variant_suffix tags branding references languages update_contact " +
			"metadata kudos"),
			values{"type": append([]string{"desktop"}, keys(componentKinds)...), "priority": nil,
				"merge": words("append replace remove-component"), "date_eol": nil}},
		"description": {words("p ul ol heading"), lang},
		"p":           {markup, lang},
		"li":          {markup, lang},
		"heading":     {markup, lang},
		"em":          {markup, nil},
		"code":        {markup, nil},
		"ul":          {words("li"), lang},
		"ol":          {words("li"), lang},
		"name":        {nil, lang},
		"summary":     {nil, lang},
		"developer":   {words("name"), values{"id": nil}},
		"screenshots": {words("screenshot"), nil},
		"screenshot":  {words("image video caption"), values{"type": words("default"), "environment": nil}},
		"caption":     {nil, lang},
		"image":       {nil, values{"type": words("source thumbnail"), "width": nil, "height": nil, "scale": nil, "lang": nil}},
		"video":       {nil, values{"codec": words("av1 vp9"), "container": words("matroska webm"), "width": nil, "height": nil, "scale": nil, "lang": nil}},
		"releases":    {words("release"), values{"type": words("embedded external"), "url": nil}},
		"release": {words("description issues artifacts url tags"),
			values{"version": nil, "date": nil, "timestamp": nil, "date_eol": nil,
				"type": words("stable development snapshot"), "urgency": words("low medium high critical")}},
		"artifacts":         {words("artifact"), nil},
		"artifact":          {words("location checksum size filename bundle"), values{"type": words("source binary"), "platform": nil, "bundle": nil}},
		"checksum":          {nil, values{"type": words("sha1 sha256 sha512 blake2b blake3")}},
		"size":              {nil, values{"type": words("download installed")}},
		"issues":            {words("issue"), nil},
		"issue":             {nil, values{"type": words("generic cve gcve"), "url": nil}},
		"provides":          {words("library binary font modalias firmware python3 dbus mediatype id"), nil},
		"dbus":              {nil, values{"type": words("system user")}},
		"firmware":          {nil, values{"type": words("runtime flashed"), "version": nil, "compare": nil}},
		"requires":          {items, nil},
		"recommends":        {items, nil},
		"supports":          {items, nil},
		"id":                {nil, values{"type": nil, "version": nil, "compare": compare}},
		"kernel":            {nil, values{"version": nil, "compare": compare}},
		"memory":            {nil, nil},
		"modalias":          {nil, nil},
		"control":           {nil, nil},
		"display_length":    {nil, values{"compare": compare, "side": words("shortest longest")}},
		"internet":          {nil, values{"bandwidth_mbitps": nil}},
		"categories":        {words("category"), nil},
		"keywords":          {words("keyword"), lang},
		"keyword":           {nil, lang},
		"mimetypes":         {words("mimetype"), nil},
		"url":               {nil, values{"type": keys(urlKinds), "lang": nil}},
		"icon":              {nil, values{"type": words("cached stock remote local"), "width": nil, "height": nil, "scale": nil}},
		"launchable":        {nil, values{"type": keys(launchableKinds)}},
		"bundle":            {nil, values{"type": keys(bundleKinds), "runtime": nil, "sdk": nil}},
		"translation":       {nil, values{"type": words("gettext qt"), "source_locale": nil}},
		"content_rating":    {words("content_attribute"), values{"type": words("oars-1.0 oars-1.1")}},
		"content_attribute": {nil, values{"id": oars}},
		"suggests":          {words("id"), values{"type": words("upstream heuristic")}},
		"custom":            {words("value"), nil},
		"value":             {nil, values{"key": nil}},
		"tags":              {words("tag"), nil},
		"tag":               {nil, values{"namespace": nil}},
		"branding":          {words("color"), nil},
		"color":             {nil, values{"type": words("primary"), "scheme_preference": words("light dark")}},
		"references":        {words("doi citation_cff registry"), nil},
		"registry":          {nil, values{"name": nil}},
		"languages":         {words("lang"), nil},
		"lang":              {nil, values{"percentage": nil}},
		"reviews":           {words("review"), nil},
		"agreement":         {words("agreement_section"), values{"type": nil, "version_id": nil}},
	}
	textValues = map[string][]string{
		"content_attribute": words("none mild moderate intense unknown"),
		"control":           keys(controlKinds),
		"internet":          keys(internetKinds),
	}
}

func plainName(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(name), "-", ""), "_", "")
}

// editDistance is Levenshtein with swaps of neighbours.
func editDistance(a, b []rune) int {
	var before []int
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	lower := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}
	for i := 1; i <= len(a); i++ {
		next := []int{i}
		for j := 1; j <= len(b); j++ {
			substitute := row[j-1]
			if a[i-1] != b[j-1] {
				substitute++
			}
			cost := lower(lower(row[j]+1, next[j-1]+1), substitute)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				cost = lower(cost, before[j-2]+1)
			}
			next = append(next, cost)
		}
		before, row = row, next
	}
	return row[len(b)]
}

// misspelling returns the name in known that name looks like a misspelling of,
// or "".
func misspelling(name string, known []string) string {
	if name == "" || runeLen(name) > 64 {
		return ""
	}
	for _, k := range known {
		if k == name {
			return ""
		}
	}
	sorted := append([]string(nil), known...)
	sort.Strings(sorted)
	plain := []rune(plainName(name))
	best, bestDistance := "", 0
	for _, candidate := range sorted {
		other := []rune(plainName(candidate))
		distance := 0
		if string(plain) != string(other) {
			if len(other) < 5 || len(other)-len(plain) > 2 || len(plain)-len(other) > 2 {
				continue
			}
			distance = editDistance(plain, other)
			allowed := 1
			if len(other) >= 10 {
				allowed = 2
			}
			if distance > allowed {
				continue
			}
		}
		if best == "" || distance < bestDistance {
			best, bestDistance = candidate, distance
		}
	}
	return best
}

var markupElements = map[string]bool{"description": true, "p": true, "li": true, "ul": true, "ol": true,
	"heading": true, "em": true, "code": true}

// checkSpelling notes ignored names that look misspelled, in element and below.
func (v *validator) checkSpelling(element *node) {
	here, ok := schema[element.name]
	if reportUnknown || !ok {
		return
	}
	note := func(n *node, hint string) { v.add(n, "name-possibly-misspelled", hint) }
	for _, a := range element.attrs {
		if known, ok := here.attrs[a.name]; ok {
			if match := misspelling(a.value, known); match != "" {
				note(element, element.name+"/@"+a.name+" '"+a.value+"' (did you mean '"+match+"'?)")
			}
		} else if !knownAttributes[a.name] && !strings.HasPrefix(a.name, "x-") &&
			!strings.HasPrefix(a.name, "_") && !strings.HasPrefix(a.name, "xmlns") {
			var names []string
			for k := range here.attrs {
				names = append(names, k)
			}
			if match := misspelling(a.name, names); match != "" {
				note(element, element.name+"/@"+a.name+" (did you mean @"+match+"?)")
			}
		}
	}
	if known, ok := textValues[element.name]; ok {
		value := element.value()
		if match := misspelling(value, known); match != "" {
			note(element, element.name+" '"+value+"' (did you mean '"+match+"'?)")
		}
	}
	for _, child := range element.elements() {
		listed := false
		for _, c := range here.children {
			listed = listed || c == child.name
		}
		if listed {
			v.checkSpelling(child)
		} else if !knownElements[child.name] && !strings.HasPrefix(child.name, "x-") {
			if markupElements[element.name] && htmlTags[strings.ToLower(child.name)] {
				continue
			}
			if match := misspelling(child.name, here.children); match != "" {
				note(child, child.name+" (did you mean <"+match+">?)")
			}
		}
	}
}
