// The checks of as-validator.c.

package main

import (
	"fmt"
	"strconv"
	"strings"
)

// HTML that is clearly not AppStream markup; in a description it is reported
var htmlTags = wordSet(`a abbr acronym address applet area article aside audio b base basefont bdi bdo big
	blink blockquote body br button canvas caption center cite col colgroup data datalist dd del details
	dfn dialog dir div dl dt embed fieldset figcaption figure font footer form frame frameset h1 h2 h3 h4
	h5 h6 head header hgroup hr html i iframe img input ins kbd label legend li link main map mark marquee
	menu meta meter nav nobr noframes noscript object optgroup option output param picture plaintext pre
	progress q rb rp rt rtc ruby s samp script search section select slot small source span strike strong
	style sub summary sup svg table tbody td template textarea tfoot th thead time title tr track tt u var
	video wbr math`)

func unknownInDescription(name string) bool {
	return unknownElement(name) && !htmlTags[strings.ToLower(name)]
}

// Only saying that a component ID is not reverse-DNS: info here, and never a
// reason to fail (1.2.4 warns or errs). APPSTREAMCLI_REPORT_UNKNOWN=1 restores it.
var rdnsTags = wordSet("cid-is-not-rdns cid-desktopapp-is-not-rdns cid-rdns-contains-hyphen")

func init() {
	tagData["name-possibly-misspelled"] = tagInfo{'I', "This name is not known and is ignored, but it looks like a misspelled one."}
}

var demotionAllowlist = wordSet(`release-time-missing cid-desktopapp-is-not-rdns tag-empty releases-not-in-order
	desktop-app-launchable-missing developer-name-tag-deprecated developer-id-missing url-homepage-missing`)

type issue struct {
	tag         string
	severity    byte
	hint        *string
	explanation *string
	cid         *string
	line        int
	advisory    bool // does not fail the validation, not even with --strict
}

type issueKey struct {
	file, cid string
	line      int
	tag, hint string
}

type releaseData struct {
	name string
	data []byte
}

type validator struct {
	seen        map[issueKey]bool
	perFile     map[string][]*issue
	files       []string // the keys of perFile, in insertion order
	overrides   map[string]byte
	fname       string
	cpt         *component
	currentDir  string // "" when there is none
	releaseData []releaseData
	network     *network // nil: do not use the network
}

func newValidator() *validator {
	return &validator{seen: map[issueKey]bool{}, perFile: map[string][]*issue{}, overrides: map[string]byte{}}
}

func orNull(s *string) string {
	if s == nil {
		return "(null)"
	}
	return *s
}

func (v *validator) record(file string, i *issue) {
	if _, ok := v.perFile[file]; !ok {
		v.files = append(v.files, file)
	}
	v.perFile[file] = append(v.perFile[file], i)
}

func (v *validator) add(n *node, tag string, hint ...string) {
	info, ok := tagData[tag]
	if !ok {
		panic("unknown issue tag " + tag)
	}
	i := &issue{tag: tag, severity: info.sev, explanation: &info.expl, line: -1}
	i.advisory = tag == "name-possibly-misspelled"
	if rdnsTags[tag] && !reportUnknown {
		i.severity, i.advisory = 'I', true
	}
	if s, ok := v.overrides[tag]; ok {
		i.severity, i.advisory = s, false
	}
	if len(hint) > 0 {
		i.hint = &hint[0]
	}
	if v.cpt != nil {
		i.cid = v.cpt.id
	}
	if n != nil {
		i.line = n.line
	}
	key := issueKey{v.fname, "~", i.line, tag, orNull(i.hint)}
	if key.file == "" {
		key.file = "~"
	}
	if i.cid != nil && *i.cid != "" {
		key.cid = *i.cid
	}
	if v.seen[key] {
		return
	}
	v.seen[key] = true
	v.record(v.fname, i)
}

func (v *validator) parse(data []byte, n *node) *node {
	root, message, ok := parseXML(data)
	if !ok {
		if message == "" {
			message = "Could not parse XML data (no details received)"
		} else {
			message = "Could not parse XML data: " + message
		}
		v.add(n, "xml-markup-invalid", message)
		return nil
	}
	return root
}

// ---------------------------------------------------------------- small checks

func (v *validator) checkContentEmpty(n *node, path string) {
	if n.value() == "" {
		v.add(n, "tag-empty", path)
	}
}

func (v *validator) checkTypeProperty(n *node) (string, bool) {
	prop, ok := n.prop("type")
	if prop == "" {
		v.add(n, "type-property-required", fmt.Sprintf("%s (%s)", n.name, n.raw()))
	}
	return prop, ok
}

func (v *validator) checkNoText(n *node) {
	if len(n.children) > 0 && n.children[0].kind == textNode {
		v.add(n, "tag-invalid-text-content", n.name)
	}
}

func (v *validator) invalidChild(at *node, found, allowed string) {
	v.add(at, "invalid-child-tag-name", "Found: "+found+" - Allowed: "+allowed)
}

func (v *validator) checkChildrenQuick(n *node, allowed string) {
	v.checkNoText(n)
	for _, c := range n.elements() {
		if c.name == allowed {
			v.checkContentEmpty(c, n.name+"/"+c.name)
		} else if !unknownElement(c.name) {
			v.invalidChild(n, c.name, allowed)
		}
	}
}

func (v *validator) checkNolocalized(n *node, tag, message string) {
	if _, ok := n.prop("lang"); ok {
		v.add(n, tag, message)
	}
}

func (v *validator) firstWordCapitalized(s string, allowPunct bool) bool {
	if s == "" || startsDigit(s) || allowPunct && isPunct(rune(s[0])) {
		return true
	}
	first := s
	if i := strings.IndexByte(s, ' '); i >= 0 {
		first = s[:i]
	}
	return hasUpper(first) || first == v.cpt.name
}

// ---------------------------------------------------------------- description

func (v *validator) checkMarkupProps(n *node, allowLang bool) {
	for _, a := range n.attrs {
		if allowLang && a.name == "lang" || unknown(a.name, knownAttributes) {
			continue
		}
		v.add(n, "description-markup-attribute-invalid", n.name+"/@"+a.name)
	}
}

func (v *validator) checkParagraph(n *node, depth int) {
	if depth == 0 {
		v.checkMarkupProps(n, true)
	}
	for _, c := range n.elements() {
		if c.name == "em" || c.name == "code" {
			v.checkMarkupProps(c, false)
			if depth+1 >= descMaxDepth {
				v.add(c, "description-markup-nesting-too-deep", c.name)
				continue
			}
			v.checkParagraph(c, depth+1)
		} else if !unknownInDescription(c.name) {
			v.add(c, "description-para-markup-invalid", c.name)
		}
	}
}

func (v *validator) checkBlockL10n(n *node, mode, path string, localized bool) bool {
	if mode == "catalog" {
		v.checkNolocalized(n, "catalog-localized-description-section", path)
		return localized
	}
	_, ok := n.prop("lang")
	return ok
}

func (v *validator) checkEnumeration(mode string, n *node) {
	v.checkNolocalized(n, "description-enum-group-translated", "description/"+n.name)
	v.checkMarkupProps(n, mode == "metainfo")
	for _, c := range n.elements() {
		if c.name == "li" {
			v.checkContentEmpty(c, n.name+"/"+c.name)
			v.checkParagraph(c, 0)
			if mode == "catalog" {
				v.checkNolocalized(c, "catalog-localized-description-section", "description/"+n.name+"/li")
			}
		} else if !unknownInDescription(c.name) {
			v.add(c, "description-enum-item-invalid", c.name)
		}
	}
}

func (v *validator) checkDescription(n *node, mode string, main bool) {
	firstParagraph := true
	localized, hasElements, hasUnknown := false, false, false
	if mode == "metainfo" {
		v.checkNolocalized(n, "metainfo-localized-description-tag", n.name)
	} else {
		_, localized = n.prop("lang")
	}
	for _, c := range n.children {
		if c.kind == textNode {
			v.add(c, "description-spurious-text")
		}
		if c.kind != elemNode {
			continue
		}
		hasElements = true
		name := c.name
		if unknownInDescription(name) {
			hasUnknown = true
			continue
		}
		content := c.raw()
		if name != "ul" && name != "ol" {
			v.checkContentEmpty(c, name)
		}
		switch name {
		case "p":
			pContent := strip(content)
			if main {
				content = pContent
				if firstParagraph && len(content) < 80 {
					v.add(c, "description-first-para-too-short", content)
				}
			}
			firstParagraph = false
			localized = v.checkBlockL10n(c, mode, "description/p", localized)
			if !localized && !v.firstWordCapitalized(pContent, !main) {
				v.add(n, "description-first-word-not-capitalized")
			}
			v.checkParagraph(c, 0)
		case "heading":
			heading := sanitizeTextSpaces(c.value())
			localized = v.checkBlockL10n(c, mode, "description/heading", localized)
			if !localized && runeLen(heading) > 80 {
				v.add(c, "description-heading-too-long", heading)
			}
			if !localized && !v.firstWordCapitalized(heading, true) {
				v.add(n, "description-first-word-not-capitalized")
			}
			v.checkMarkupProps(c, true)
			for _, sub := range c.elements() {
				if !unknownInDescription(sub.name) {
					v.add(sub, "description-heading-markup-invalid", sub.name)
				}
			}
		case "ul", "ol":
			v.checkEnumeration(mode, c)
		default:
			v.add(c, "description-markup-invalid", name)
		}
		if hasHyperlink(content) {
			v.add(c, "description-has-plaintext-url", name)
		}
	}
	if len(n.children) > 0 && !hasElements && !hasUnknown {
		v.add(n, "description-no-valid-content")
	}
}

// ---------------------------------------------------------------- parts of a component

func (v *validator) checkAppearOnce(n *node, known map[string]bool, translatable bool) {
	id := n.name
	if lang, ok := n.prop("lang"); ok {
		if translatable {
			id = fmt.Sprintf("%s (lang=%s)", n.name, lang)
		} else {
			v.add(n, "tag-not-translatable", n.name)
		}
	}
	if known[id] {
		v.add(n, "tag-duplicated", id)
	}
	known[id] = true
}

func (v *validator) checkComponentID(n *node) {
	cid := n.raw()
	if cid != "" && isPunct(rune(cid[0])) {
		v.add(n, "cid-punctuation-prefix", cid)
	}
	if v.cpt.merge {
		return
	}
	var parts []string
	if cid != "" {
		parts = strings.Split(cid, ".")
	}
	if len(parts) < 3 {
		if v.cpt.kind == "desktop-application" {
			v.add(n, "cid-desktopapp-is-not-rdns", cid)
		} else {
			v.add(n, "cid-is-not-rdns", cid)
		}
	} else {
		if !dataTLD[parts[0]] {
			v.add(n, "cid-maybe-not-rdns", cid)
		}
		for _, p := range parts[:2] {
			if hasUpper(p) {
				v.add(n, "cid-domain-not-lowercase", cid)
			}
		}
	}
	uppercase := false
	for _, c := range cid {
		if !isAlnum(c) && !strings.ContainsRune(".-_", c) {
			v.add(n, "cid-invalid-character", fmt.Sprintf("%s: '%c'", cid, c))
			break
		}
		if !uppercase && isUpper(c) {
			uppercase = true
			v.add(n, "cid-contains-uppercase-letter", cid)
		}
	}
	for _, p := range parts {
		if startsDigit(p) {
			v.add(n, "cid-has-number-prefix", fmt.Sprintf("%s: %s \u2192 _%s", cid, p, p))
			break
		}
	}
	if len(parts) >= 3 {
		for _, p := range parts[:len(parts)-1] {
			if strings.Contains(p, "-") {
				v.add(n, "cid-rdns-contains-hyphen", cid)
				break
			}
		}
	}
	group := v.cpt.projectGroup
	for _, a := range []struct {
		match             bool
		prefix, shortName string
	}{
		{group == "Freedesktop" || group == "FreeDesktop", "org.freedesktop.", "freedesktop"},
		{group == "KDE", "org.kde.", "kde"},
		{group == "GNOME", "org.gnome.", "gnome"},
	} {
		if a.match && !strings.HasPrefix(cid, a.prefix) {
			v.add(n, "cid-missing-affiliation-"+a.shortName, cid)
		}
	}
}

func (v *validator) checkProjectLicense(n *node) {
	s := n.value()
	tokens := spdxTokenize(s)
	if len(tokens) == 0 {
		return
	}
	for _, t := range tokens {
		if isLiteralToken(t) {
			v.add(n, "spdx-license-unknown", t)
			return
		}
	}
	if !spdxValidExpression(s) {
		v.add(n, "spdx-expression-invalid", s)
	}
}

func (v *validator) checkMetadataLicense(n *node) {
	s := n.value()
	tokens := spdxTokenize(s)
	switch {
	case contains(tokens, "(") || contains(tokens, ")"):
		v.add(n, "metadata-license-too-complex", s)
	case len(tokens) == 0:
	case !anyLiteral(tokens) && !spdxValidExpression(s):
		v.add(n, "spdx-expression-invalid", s)
	case !spdxIsMetadataLicense(s):
		v.add(n, "metadata-license-invalid", s)
	}
}

func (v *validator) checkUpdateContact(n *node) {
	s := n.raw()
	for _, x := range []string{"@", "_at_", "_AT_", "."} {
		if strings.Contains(s, x) {
			return
		}
	}
	v.add(n, "update-contact-no-mail", s)
}

func usertagValid(s string) bool {
	for _, c := range s {
		if !(isAlnum(c) && !isUpper(c) || strings.ContainsRune(".-_", c)) {
			return false
		}
	}
	return true
}

func (v *validator) checkTags(n *node) {
	for _, c := range n.elements() {
		if c.name != "tag" {
			if !unknownElement(c.name) {
				v.invalidChild(n, n.name, "tag")
			}
			continue
		}
		v.checkContentEmpty(c, "tags/tag")
		namespace, ok := c.prop("namespace")
		if !ok {
			v.add(c, "usertag-missing-namespace")
		} else if !usertagValid(namespace) {
			v.add(c, "usertag-invalid", namespace)
		} else if value := c.value(); !usertagValid(value) {
			v.add(c, "usertag-invalid", value)
		}
	}
}

func (v *validator) checkReferences(n *node) {
	for _, c := range n.elements() {
		if unknownElement(c.name) {
			continue
		}
		value := c.value()
		if value == "" {
			v.add(c, "reference-value-missing")
		}
		switch c.name {
		case "doi":
			if hasHyperlink(value) || !strings.Contains(value, "/") {
				v.add(c, "reference-doi-invalid", value)
			}
		case "citation_cff":
			if !hasHyperlink(value) || !strings.HasSuffix(value, ".cff") {
				v.add(c, "reference-citation-url-invalid", value)
			}
		case "registry":
			registry, ok := c.prop("name")
			if !ok {
				v.add(c, "reference-registry-name-missing")
			} else if !dataRegistries[registry] && !unknown(registry, dataRegistries) {
				v.add(c, "reference-registry-name-unknown", registry)
			}
		}
	}
}

func (v *validator) checkDeveloper(n *node) {
	id, ok := n.prop("id")
	if !ok {
		v.add(n, "developer-id-missing")
	} else {
		if !strings.ContainsAny(id, "@.") {
			v.add(n, "developer-id-invalid")
		}
		for _, c := range id {
			if isUpper(c) || c < '!' || c > '~' {
				v.add(n, "developer-id-invalid", id)
				break
			}
		}
	}
	found := false
	for _, c := range n.elements() {
		if c.name == "name" {
			found = true
			if hasHyperlink(c.value()) {
				v.add(c, "developer-name-has-url")
			}
		}
	}
	if !found {
		v.add(n, "developer-name-missing")
	}
}

func (v *validator) checkScreenshots(n *node) {
	haveDefault := false
	for _, shot := range n.elements() {
		if shot.name != "screenshot" && unknownElement(shot.name) {
			continue
		}
		var scale1, image, video, caption, source, unknownChild, unknownType bool
		sourceLangs := map[string]bool{}
		isDefault := shot.attr("type") == "default"
		haveDefault = haveDefault || isDefault
		if style, ok := shot.prop("environment"); ok && !dataStyles[style] && !unknown(style, dataStyles) {
			v.add(shot, "screenshot-invalid-env-style", style)
		}
		if shot.name != "screenshot" {
			v.invalidChild(shot, shot.name, "screenshot")
		}
		for _, c := range shot.elements() {
			if unknownElement(c.name) {
				unknownChild = true
				continue
			}
			var present [3]bool
			var sizes [3]string
			for i, a := range []string{"width", "height", "scale"} {
				sizes[i], present[i] = c.prop(a)
				if present[i] && !verifyInteger(sizes[i], 1) {
					v.add(c, "screenshot-invalid-"+a, sizes[i])
				}
			}
			if s, _ := strtoll(sizes[2]); !present[2] || s == 1 {
				scale1 = true
			}
			switch c.name {
			case "image":
				url := c.value()
				image = true
				kind := c.attr("type")
				if kind != "" && kind != "source" && kind != "thumbnail" {
					if unknownValue(kind) {
						unknownType = true
					} else {
						v.add(c, "screenshot-image-invalid-type", kind)
					}
				}
				if kind == "thumbnail" {
					if !present[0] {
						v.add(c, "screenshot-image-missing-width")
					}
					if !present[1] {
						v.add(c, "screenshot-image-missing-height")
					}
				}
				if kind == "" || kind == "source" {
					if lang, ok := c.prop("lang"); !ok {
						if source {
							v.add(c, "screenshot-image-source-duplicated")
						}
						source = true
					} else {
						if sourceLangs[lang] {
							v.add(c, "screenshot-image-source-duplicated", lang)
						}
						sourceLangs[lang] = true
					}
				}
				if !isWebURL(url) {
					v.add(c, "web-url-expected", url)
					continue
				}
				if !strings.HasPrefix(url, "https://") {
					v.add(c, "screenshot-media-url-not-secure", url)
				}
				v.checkWebURL(c, url, "screenshot-image-not-found")
			case "video":
				url := c.value()
				video = true
				if isDefault {
					v.add(shot, "screenshot-default-contains-video")
				}
				v.checkWebURL(c, url, "screenshot-video-not-found")
				if !isWebURL(url) {
					v.add(c, "web-url-expected", url)
					continue
				}
				if !strings.HasPrefix(url, "https://") {
					v.add(c, "screenshot-media-url-not-secure", url)
				}
				v.checkVideo(c, url)
			case "caption":
				caption = true
			default:
				v.invalidChild(c, c.name, "caption; image; video")
			}
		}
		switch {
		case !image && !video:
			if !unknownChild {
				v.add(shot, "screenshot-no-media")
			}
		case image && video:
			v.add(shot, "screenshot-mixed-images-videos")
		case image && !source && !unknownType:
			if sourceLangs["en"] {
				v.add(shot, "screenshot-image-no-source-but-en-locale")
			} else {
				v.add(shot, "screenshot-image-no-source")
			}
		}
		if image && !scale1 {
			v.add(shot, "screenshot-no-unscaled-image")
		}
		if !caption {
			v.add(shot, "screenshot-no-caption")
		}
	}
	if !haveDefault {
		v.add(n, "screenshot-default-missing")
	}
}

func (v *validator) checkVideo(n *node, url string) {
	if codec := n.attr("codec"); codec == "" {
		v.add(n, "screenshot-video-codec-missing")
	} else if codec != "av1" && codec != "vp9" && !unknownValue(codec) {
		v.add(n, "screenshot-video-codec-invalid", codec)
	}
	unknownContainer := false
	switch container := n.attr("container"); container {
	case "":
		v.add(n, "screenshot-video-container-missing")
	case "matroska", "webm", "mkv":
	default:
		if unknownValue(container) {
			unknownContainer = true
		} else {
			v.add(n, "screenshot-video-container-invalid", container)
		}
	}
	base := "/"
	if trimmed := strings.TrimRight(url, "/"); trimmed != "" {
		base = trimmed[strings.LastIndexByte(trimmed, '/')+1:]
	}
	if i := strings.IndexByte(base, '?'); i >= 0 {
		base = base[:i]
	}
	if i := strings.IndexByte(base, '#'); i >= 0 {
		base = base[:i]
	}
	lower := asciiLower(base)
	if strings.Contains(lower, ".") && !strings.HasSuffix(lower, ".mkv") &&
		!strings.HasSuffix(lower, ".webm") && !unknownContainer {
		v.add(n, "screenshot-video-file-wrong-container", base)
	}
}

func (v *validator) checkWebURL(n *node, url, tag string) {
	if strings.HasPrefix(url, "ftp:") {
		v.add(n, "url-uses-ftp", url)
	} else if !isURLFormat(url) {
		v.add(n, tag, url+" - URL format is invalid.")
	} else if v.network != nil {
		if message := v.network.checkExists(url); message != "" {
			v.add(n, tag, url+" - "+message)
		}
	}
}

func (v *validator) checkRelations(n *node, known map[string]string, kind string) {
	cpt := v.cpt
	v.checkNoText(n)
	for _, item := range n.elements() {
		name := item.name
		content := item.value()
		if !relationItems[name] {
			if !unknownElement(name) {
				v.add(item, "relation-invalid-tag", name)
			}
			continue
		}
		if content == "" && cpt.kind != "firmware" && name != "firmware" {
			v.add(item, "relation-item-no-value")
			continue
		}
		if cpt.id != nil && content == *cpt.id {
			v.add(item, "circular-component-relation")
		}
		canVersion := name == "id" || name == "kernel" || name == "firmware"
		canCompare := canVersion || name == "memory" || name == "display_length"
		version, hasVersion := item.prop("version")
		compare, hasCompare := item.prop("compare")
		if hasVersion {
			if !canVersion {
				v.add(item, "relation-item-has-version", name)
				continue
			}
			if compare == "" {
				v.add(item, "relation-item-missing-compare")
				continue
			}
		}
		if canCompare && hasCompare && !compareKinds[compare] {
			if !unknown(compare, compareKinds) {
				v.add(item, "relation-item-invalid-vercmp", compare)
			}
		} else if !canCompare && hasCompare {
			v.add(item, "relation-item-has-vercmp", compare)
		}
		if kind == "requires" {
			if name == "memory" {
				v.add(item, "relation-memory-in-requires")
			} else if name == "control" {
				v.add(item, "relation-control-in-requires")
			}
		}
		switch name {
		case "control":
			if !controlKinds[content] && !unknown(content, controlKinds) {
				v.add(item, "relation-control-value-invalid", content)
			}
		case "display_length":
			if !verifyInteger(content, 1) {
				v.add(item, "relation-display-length-value-invalid", content)
			}
			if side, ok := item.prop("side"); ok && side != "shortest" && side != "longest" && !unknownValue(side) {
				v.add(item, "relation-display-length-side-property-invalid", side)
			}
		case "hardware":
			if strings.HasPrefix(content, "{") || strings.HasSuffix(content, "}") || strings.Count(content, "-") != 4 {
				v.add(item, "relation-hardware-value-invalid", content)
			}
		case "memory":
			if !verifyInteger(content, 1) {
				v.add(item, "relation-memory-value-invalid", content)
			}
		case "internet":
			bandwidth, has := item.prop("bandwidth_mbitps")
			id := "rel::" + kind + "/internet"
			if !internetKinds[content] && !unknown(content, internetKinds) {
				v.add(item, "relation-internet-value-invalid", content)
			}
			if has && content == "offline-only" {
				v.add(item, "relation-internet-bandwidth-offline")
			}
			if has && !verifyInteger(bandwidth, 1) {
				v.add(item, "relation-internet-bandwidth-value-invalid", bandwidth)
			}
			if _, dup := known[id]; dup {
				v.add(item, "tag-duplicated", "internet")
			} else {
				known[id] = content
			}
		}
		c, ver := "(null)", "(null)"
		if hasCompare {
			c = compare
		}
		if hasVersion {
			ver = version
		}
		id := "rel::" + name + "/" + content + c + ver
		if previous, dup := known[id]; dup {
			v.add(item, "relation-item-redefined", previous+" & "+kind)
		} else {
			known[id] = kind
		}
	}
}

func (v *validator) checkProvides(n *node) {
	for _, item := range n.elements() {
		name := item.name
		if unknownElement(name) {
			continue
		}
		content := item.value()
		if content == "" {
			v.add(item, "tag-empty", name)
		}
		switch name {
		case "id":
			if v.cpt.id != nil && content == *v.cpt.id {
				v.add(item, "circular-component-relation")
			}
		case "library", "binary", "font", "modalias", "firmware", "python3", "dbus", "mediatype":
		default:
			v.add(item, "unknown-provides-item-type", name)
		}
	}
}

func (v *validator) checkDate(n *node, date string) {
	if !validISO8601(date) {
		v.add(n, "invalid-iso8601-date", date)
	}
}

func (v *validator) checkTriplet(n *node, triplet string) {
	var parts []string
	if triplet != "" {
		parts = strings.SplitN(triplet, "-", 3)
	}
	if len(parts) != 3 {
		v.add(n, "artifact-invalid-platform-triplet", strconv.Itoa(len(parts))+" != 3")
		return
	}
	for i, data := range []map[string]bool{dataArch, dataOSKernel, dataOSEnv} {
		part := parts[i]
		if part != "any" && !data[part] {
			if !unknown(part, data) {
				label := []string{"Architecture", "OS/Kernel", "OS/Environment"}[i]
				v.add(n, "artifact-invalid-platform-triplet", label+" invalid: "+part)
			}
			return
		}
	}
}

func (v *validator) checkWebLink(n *node, url string) {
	if !isWebURL(url) {
		v.add(n, "web-url-expected", url)
	} else if !strings.HasPrefix(url, "https://") {
		v.add(n, "url-not-secure", url)
	}
}

func (v *validator) checkArtifact(n *node) {
	if prop, ok := n.prop("type"); ok && prop != "source" && prop != "binary" && !unknownValue(prop) {
		v.add(n, "artifact-type-invalid", prop)
	}
	if prop, ok := n.prop("platform"); ok {
		v.checkTriplet(n, prop)
	}
	if prop, ok := n.prop("bundle"); ok && !bundleKinds[prop] && !unknown(prop, bundleKinds) {
		v.add(n, "artifact-bundle-type-invalid", prop)
	}
	for _, c := range n.elements() {
		switch c.name {
		case "location":
			v.checkWebLink(c, c.value())
		case "checksum":
			kind, ok := c.prop("type")
			switch kind {
			case "sha1", "sha256", "sha512", "blake2b", "blake3":
			default:
				if !unknown(kind, map[string]bool{"none": true}) {
					if !ok {
						kind = "(null)"
					}
					v.add(c, "artifact-checksum-type-invalid", kind)
				}
			}
		case "size":
			kind, ok := c.prop("type")
			if kind != "download" && kind != "installed" && !unknownValue(kind) {
				if !ok {
					kind = "(null)"
				}
				v.add(c, "artifact-size-type-invalid", kind)
			}
		case "filename":
			if name := c.value(); strings.HasPrefix(name, "/") || strings.HasPrefix(name, ".") {
				v.add(c, "artifact-filename-not-basename", name)
			}
		default:
			if !unknownElement(c.name) {
				v.add(c, "unknown-tag", c.name)
			}
		}
	}
}

var (
	cveRe  = regexpMust(`^CVE-[0-9]{4}-[0-9]+$`)
	gcveRe = regexpMust(`^(?:GCVE-0-[0-9]{4}-[0-9]+|GCVE-[1-9][0-9]*-[A-Za-z0-9](?:[A-Za-z0-9._+\-]*[A-Za-z0-9])?)$`)
)

func (v *validator) checkReleaseIssue(n *node) {
	prop := n.attr("type")
	switch prop {
	case "", "generic", "cve", "gcve":
	default:
		if !unknownValue(prop) {
			v.add(n, "release-issue-type-invalid", prop)
		}
	}
	if url, ok := n.prop("url"); ok {
		v.checkWebLink(n, url)
	}
	value := n.value()
	if prop == "cve" && !cveRe.MatchString(value) {
		v.add(n, "release-issue-is-cve-but-no-cve-id", value)
	} else if prop == "gcve" && (len(value) > 100 || !gcveRe.MatchString(value)) {
		v.add(n, "release-issue-is-gcve-but-no-gcve-id", value)
	}
}

func (v *validator) checkRelease(n *node, mode string) {
	if strip(n.attr("version")) == "" {
		v.add(n, "release-version-missing", "version")
	}
	kind := n.attr("type")
	if k, ok := n.prop("type"); ok && k != "stable" && k != "development" && k != "snapshot" && !unknownValue(k) {
		v.add(n, "release-type-invalid", k)
	}
	if date := n.attr("date"); date != "" {
		v.checkDate(n, date)
	} else if timestamp := n.attr("timestamp"); timestamp == "" {
		if kind == "snapshot" {
			v.add(n, "release-time-missing-for-snapshot", "date")
		} else {
			v.add(n, "release-time-missing", "date")
		}
	} else if !verifyInteger(timestamp, 3000) {
		v.add(n, "release-timestamp-invalid", timestamp)
	}
	if eol, ok := n.prop("date_eol"); ok {
		v.checkDate(n, eol)
	}
	if u, ok := n.prop("urgency"); ok && u != "low" && u != "medium" && u != "high" && u != "critical" &&
		!unknownValue(u) {
		v.add(n, "release-urgency-invalid", u)
	}
	for _, c := range n.elements() {
		switch c.name {
		case "description":
			v.checkDescription(c, mode, false)
		case "url":
			v.checkWebLink(c, c.value())
		case "artifacts", "issues":
			wanted := c.name[:len(c.name)-1]
			for _, sub := range c.elements() {
				if sub.name != wanted {
					if !unknownElement(sub.name) {
						v.invalidChild(sub, sub.name, wanted)
					}
				} else if wanted == "artifact" {
					v.checkArtifact(sub)
				} else {
					v.checkReleaseIssue(sub)
				}
			}
		case "tags":
			v.checkTags(c)
		case "p", "ol", "ul", "li", "heading":
			v.add(n, "release-description-outside-tag", c.name)
		default:
			if !unknownElement(c.name) {
				v.add(c, "unknown-tag", c.name)
			}
		}
	}
}

func (v *validator) checkReleasesNode(n *node, mode string) {
	for _, c := range n.elements() {
		if c.name == "release" {
			v.checkRelease(c, mode)
		} else if !unknownElement(c.name) {
			v.invalidChild(c, c.name, "release")
		}
	}
}

func (v *validator) findReleaseData() *releaseData {
	// without an ID, g_strconcat() leaves nothing of the expected name
	cid, expected := "", ""
	if v.cpt.id != nil {
		cid, expected = *v.cpt.id, *v.cpt.id+".releases.xml"
	}
	for i := range v.releaseData {
		if strings.HasPrefix(v.releaseData[i].name, expected) {
			return &v.releaseData[i]
		}
	}
	if v.currentDir == "" || strings.ContainsAny(cid, "/\x00") {
		return nil
	}
	for _, parts := range [][]string{{"releases", expected}, {expected}, {expected + ".in"}} {
		path := v.currentDir
		for _, p := range parts {
			if p != "" {
				path = joinPath(path, p)
			}
		}
		if !exists(path) {
			continue
		}
		data, err := readFile(path, "", false)
		if err != nil {
			saved := v.fname
			v.fname = expected
			v.add(nil, "file-read-failed", "Error reading file \u201c"+path+"\u201d: "+errorText(err))
			v.fname = saved
			return nil
		}
		v.releaseData = append(v.releaseData, releaseData{baseName(path), data})
		return &v.releaseData[len(v.releaseData)-1]
	}
	return nil
}

func (v *validator) checkReleases(n *node, mode string) {
	kind := n.attr("type")
	if kind != "" && kind != "embedded" && kind != "external" && !unknownValue(kind) {
		v.add(n, "releases-type-invalid", kind)
	}
	if kind != "external" {
		v.checkReleasesNode(n, mode)
		return
	}
	if url, ok := n.prop("url"); ok {
		if !strings.HasPrefix(url, "https:") {
			v.add(n, "releases-url-insecure", url)
		}
		if v.network != nil {
			if r := v.network.download(url); r.message != "" {
				v.add(n, "releases-download-failed", r.message)
			} else {
				name := url
				if !strings.HasPrefix(url, "http") {
					name = strings.TrimRight(url, "/")
					name = name[strings.LastIndexByte(name, '/')+1:]
				}
				if name == "" {
					name = "."
				}
				v.checkExternalReleases(n, r.body, name, mode, true)
			}
		}
	}
	pair := v.findReleaseData()
	if pair == nil {
		v.add(n, "releases-external-not-found")
		return
	}
	if root := v.checkExternalReleases(n, pair.data, pair.name, mode, false); root != nil {
		v.cpt.loadReleases(root)
	}
}

func (v *validator) checkExternalReleases(n *node, data []byte, name, mode string, downloaded bool) *node {
	saved := v.fname
	v.fname = name
	var root *node
	if len(data) == 0 && downloaded {
		v.add(n, "xml-markup-invalid", "The XML document is empty.")
	} else if root = v.parse(data, n); root != nil {
		v.checkReleasesNode(root, mode)
		v.checkSpelling(root)
	}
	v.fname = saved
	return root
}

func (v *validator) checkContentRating(n *node) {
	kind := n.attr("type")
	if kind == "" {
		v.add(n, "content-rating-type-missing")
		return
	}
	if kind != "oars-1.0" && kind != "oars-1.1" {
		if !unknownValue(kind) {
			v.add(n, "content-rating-type-invalid", kind)
		}
		return
	}
	version := 1
	if kind == "oars-1.0" {
		version = 0
	}
	known := map[string]bool{}
	for _, c := range n.elements() {
		if c.name != "content_attribute" {
			if !unknownElement(c.name) {
				v.add(c, "content-rating-invalid-tag", c.name)
			}
			continue
		}
		id := c.attr("id")
		if id == "" {
			v.add(c, "content-attribute-id-missing")
			continue
		}
		info, ok := oarsData[id]
		if !ok || info.ver > version {
			if !(!ok && unknownValue(id)) {
				v.add(c, "content-attribute-id-invalid", id)
			}
			continue
		}
		value := c.value()
		index := -1
		for i, x := range contentValues {
			if x == value {
				index = i
			}
		}
		switch {
		case value == "":
			v.add(c, "content-attribute-value-empty")
		case index < 0:
			if !unknown(value, map[string]bool{"unknown": true}) {
				v.add(c, "content-attribute-value-unknown", value)
			}
		case info.mask[index] != '1':
			v.add(c, "content-attribute-value-invalid", id+" @ "+value)
		case known[id]:
			v.add(c, "content-attribute-id-duplicated", id)
		default:
			known[id] = true
		}
	}
}

func (v *validator) checkBranding(n *node) {
	known := map[string]bool{}
	for _, c := range n.elements() {
		if c.name != "color" {
			if !unknownElement(c.name) {
				v.invalidChild(c, c.name, "color")
			}
			continue
		}
		skip := false
		kind, hasKind := c.prop("type")
		if kind != "primary" {
			if unknownValue(kind) {
				skip = true
			} else if hasKind {
				v.add(c, "branding-color-type-invalid", kind)
			} else {
				v.add(c, "branding-color-type-invalid", "?")
			}
		}
		scheme, hasScheme := c.prop("scheme_preference")
		if hasScheme && scheme != "light" && scheme != "dark" {
			if unknownValue(scheme) {
				skip = true
			} else {
				v.add(c, "branding-color-scheme-type-invalid", scheme)
			}
		}
		if _, ok := c.prop("schema_preference"); ok {
			v.add(c, "branding-color-scheme-wrong-property", "schema_preference")
		}
		color := c.value()
		if !strings.HasPrefix(color, "#") || len(color) != 7 && len(color) != 9 {
			v.add(c, "branding-color-invalid", color)
		}
		if skip {
			continue
		}
		key := "unknown/"
		if kind == "primary" {
			key = "primary/"
		}
		if scheme == "light" || scheme == "dark" {
			key += scheme
		}
		if known[key] {
			v.add(c, "branding-color-duplicated", key)
		}
		known[key] = true
	}
}

func (v *validator) checkCustom(n *node) {
	keys := map[string]bool{}
	for _, c := range n.elements() {
		if c.name != "value" {
			if !unknownElement(c.name) {
				v.add(c, "custom-invalid-tag", c.name)
			}
			continue
		}
		key, ok := c.prop("key")
		if !ok {
			v.add(c, "custom-key-missing")
			continue
		}
		if keys[key] {
			v.add(c, "custom-key-duplicated", key)
		}
		keys[key] = true
		if c.value() == "" {
			v.add(c, "custom-value-empty")
		}
	}
}

// ---------------------------------------------------------------- a component

func (v *validator) checkComponent(root *node, mode string) *component {
	cpt := newComponent(root, mode)
	v.cpt = cpt
	found := map[string]bool{}
	knownRelations := map[string]string{}
	knownLaunchables := map[[2]string]bool{}
	knownURLs := map[string]bool{}
	hasMetadataLicense := false

	ctype, hasType := root.prop("type")
	unknownKind := hasType && ctype != "desktop" && unknown(ctype, componentKinds)
	if hasType && ctype != "desktop" && !componentKinds[ctype] && !unknownKind {
		v.add(root, "component-type-invalid", ctype)
	}
	if eol, ok := root.prop("date_eol"); ok {
		v.checkDate(root, eol)
	}
	if cpt.priority != 0 && mode == "metainfo" {
		v.add(root, "component-priority-in-metainfo")
	}
	if cpt.merge && mode == "metainfo" {
		v.add(root, "component-merge-in-metainfo")
	}
	if cpt.id == nil || *cpt.id == "" {
		v.add(nil, "component-id-missing")
	}
	if cpt.name == "" && !cpt.merge {
		v.add(nil, "component-name-missing")
	}
	if cpt.summary == "" && !cpt.merge {
		v.add(nil, "component-summary-missing")
	}

	for _, n := range root.elements() {
		name := n.name
		content := n.value()
		valid, canBeEmpty := true, false
		switch {
		case name == "id":
			if _, ok := n.prop("type"); ok {
				v.add(n, "id-tag-has-type", content)
			}
			v.checkComponentID(n)
			v.checkAppearOnce(n, found, false)
		case name == "metadata_license":
			hasMetadataLicense = true
			v.checkAppearOnce(n, found, false)
			if mode == "metainfo" {
				v.checkMetadataLicense(n)
			}
		case name == "pkgname":
			if content != "" && !externIDValid(content, "+-._:") {
				v.add(n, "pkgname-invalid-chars", content)
			}
		case name == "source_pkgname" || name == "project_group" || name == "name_variant_suffix":
			v.checkAppearOnce(n, found, false)
		case name == "name":
			v.checkAppearOnce(n, found, true)
			if strings.HasSuffix(content, ".") {
				v.add(n, "name-has-dot-suffix", content)
			}
		case name == "summary":
			_, translated := n.prop("lang")
			v.checkAppearOnce(n, found, true)
			if !translated && strings.HasSuffix(content, ".") {
				v.add(n, "summary-has-dot-suffix", content)
			}
			if strings.ContainsAny(content, "\n\t") {
				v.add(n, "summary-has-tabs-or-linebreaks")
			}
			if hasHyperlink(content) {
				v.add(n, "summary-has-url", name)
			}
			if !translated && !v.firstWordCapitalized(content, false) {
				v.add(n, "summary-first-word-not-capitalized")
			}
			if !translated && len(content) > 100 {
				v.add(n, "summary-too-long", content)
			}
		case name == "description":
			v.checkAppearOnce(n, found, true)
			v.checkDescription(n, mode, true)
		case name == "icon":
			v.checkIcon(n, mode, content)
		case name == "url":
			if kind := n.attr("type"); kind != "" && unknown(kind, urlKinds) {
				continue
			}
			prop, ok := v.checkTypeProperty(n)
			if !urlKinds[prop] {
				if !ok {
					prop = "(null)"
				}
				v.add(n, "url-invalid-type", prop)
			} else if knownURLs[prop] {
				v.add(n, "url-redefined", prop)
			} else {
				knownURLs[prop] = true
			}
			if !isWebURL(content) {
				v.add(n, "web-url-expected", content)
				continue
			}
			if !strings.HasPrefix(content, "https://") {
				v.add(n, "url-not-secure", content)
			}
			v.checkWebURL(n, content, "url-not-reachable")
		case name == "categories":
			v.checkAppearOnce(n, found, false)
			v.checkChildrenQuick(n, "category")
		case name == "keywords":
			v.checkChildrenQuick(n, "keyword")
			if mode == "metainfo" {
				v.checkAppearOnce(n, found, true)
				v.checkNolocalized(n, "metainfo-localized-keywords-tag", n.name)
			}
		case name == "mimetypes":
			v.checkAppearOnce(n, found, false)
			v.checkChildrenQuick(n, "mimetype")
			v.add(n, "mimetypes-tag-deprecated")
		case name == "provides":
			v.checkAppearOnce(n, found, false)
			v.checkProvides(n)
		case name == "screenshots":
			v.checkAppearOnce(n, found, false)
			v.checkScreenshots(n)
		case name == "project_license":
			v.checkAppearOnce(n, found, false)
			v.checkProjectLicense(n)
		case name == "developer":
			v.checkAppearOnce(n, found, true)
			v.checkDeveloper(n)
		case name == "developer_name":
			if _, ok := n.prop("lang"); !ok {
				v.add(n, "developer-name-tag-deprecated")
			}
		case name == "compulsory_for_desktop":
			if !dataDesktops[content] && !(content != "" && unknown(content, dataDesktops)) {
				v.add(n, "unknown-desktop-id", content)
			}
		case name == "releases":
			v.checkAppearOnce(n, found, false)
			v.checkReleases(n, mode)
			canBeEmpty = true
		case name == "languages":
			v.checkAppearOnce(n, found, false)
			v.checkChildrenQuick(n, "lang")
		case name == "translation" && mode == "metainfo":
			prop, ok := v.checkTypeProperty(n)
			if ok && prop != "gettext" && prop != "qt" && !unknownValue(prop) {
				v.add(n, "unknown-desktop-id", prop)
			}
		case name == "launchable":
			if kind := n.attr("type"); kind != "" && unknown(kind, launchableKinds) {
				continue
			}
			prop, ok := v.checkTypeProperty(n)
			if !launchableKinds[prop] {
				if !ok {
					prop = "(null)"
				}
				v.add(n, "launchable-unknown-type", prop)
			} else if knownLaunchables[[2]string{prop, content}] {
				v.add(n, "launchable-duplicated", content)
			} else {
				knownLaunchables[[2]string{prop, content}] = true
			}
		case name == "extends":
			if cpt.id != nil && content == *cpt.id {
				v.add(n, "circular-component-relation")
			}
		case name == "bundle":
			if kind := n.attr("type"); kind != "" && unknown(kind, bundleKinds) {
				continue
			}
			prop, ok := v.checkTypeProperty(n)
			if ok && !bundleKinds[prop] {
				v.add(n, "bundle-unknown-type", prop)
			}
			if content != "" && !externIDValid(content, "+-._:/") {
				v.add(n, "bundle-id-invalid-chars", content)
			}
		case name == "update_contact":
			if mode == "catalog" {
				v.add(n, "update-contact-in-catalog-data")
			} else {
				v.checkAppearOnce(n, found, false)
				v.checkUpdateContact(n)
			}
		case name == "suggests" || name == "replaces":
			v.checkAppearOnce(n, found, false)
			v.checkChildrenQuick(n, "id")
		case name == "content_rating":
			v.checkAppearOnce(n, found, false)
			v.checkContentRating(n)
			canBeEmpty = true
		case name == "requires" || name == "recommends" || name == "supports":
			v.checkAppearOnce(n, found, false)
			v.checkRelations(n, knownRelations, name)
		case name == "agreement":
			v.checkChildrenQuick(n, "agreement_section")
		case name == "branding":
			v.checkAppearOnce(n, found, false)
			v.checkBranding(n)
		case name == "tags":
			v.checkAppearOnce(n, found, false)
			v.checkTags(n)
		case name == "references":
			v.checkAppearOnce(n, found, false)
			v.checkReferences(n)
		case name == "custom":
			v.checkAppearOnce(n, found, false)
			v.checkCustom(n)
		case name == "metadata" || name == "kudos":
			v.add(n, "nonstandard-gnome-extension", name)
			valid = false
		case !strings.HasPrefix(name, "x-"):
			if !unknownElement(name) {
				v.add(n, "unknown-tag", name)
			}
			valid = false
		}
		if valid && !canBeEmpty {
			v.checkContentEmpty(n, name)
		}
	}

	v.checkComponentRest(cpt, mode, found, hasMetadataLicense, unknownKind)
	v.checkSpelling(root)
	v.cpt = nil
	return cpt
}

func (v *validator) checkIcon(n *node, mode, content string) {
	if kind := n.attr("type"); kind != "" &&
		unknown(kind, map[string]bool{"cached": true, "stock": true, "remote": true, "local": true}) {
		return
	}
	prop, ok := v.checkTypeProperty(n)
	if (prop == "cached" || prop == "stock") && (strings.Contains(content, "/") || isWebURL(content)) {
		v.add(n, "icon-stock-cached-has-url")
	}
	if prop == "remote" {
		if isWebURL(content) {
			if !strings.HasPrefix(content, "https://") {
				v.add(n, "icon-remote-not-secure", content)
			}
			v.checkWebURL(n, content, "icon-remote-not-found")
		} else {
			v.add(n, "icon-remote-no-url", content)
		}
	}
	if mode == "metainfo" && ok && prop != "stock" && prop != "remote" {
		v.add(n, "metainfo-invalid-icon-type", prop)
	}
	if i := strings.LastIndexByte(content, '.'); prop != "stock" && i >= 0 {
		ext := content[i+1:]
		if ext != "" && !strings.Contains(ext, "/") {
			switch asciiLower(ext) {
			case "png", "jxl", "svg", "svgz":
			default:
				v.add(n, "icon-format-unsupported", content)
			}
		}
	}
}

func (v *validator) checkComponentRest(cpt *component, mode string, found map[string]bool,
	hasMetadataLicense, unknownKind bool) {
	kind := cpt.kind
	isApp := kind == "desktop-application" || kind == "console-application" || kind == "web-application"
	if !hasMetadataLicense && mode == "metainfo" {
		v.add(nil, "metadata-license-missing")
	}
	if !cpt.description["C"] {
		switch {
		case isApp:
			v.add(nil, "app-description-required")
		case kind == "font":
			v.add(nil, "font-description-missing")
		case kind == "driver" || kind == "firmware":
			v.add(nil, "driver-firmware-description-missing")
		case kind != "generic" && !unknownKind:
			v.add(nil, "description-missing")
		}
		english, ok := cpt.description["en"]
		if !ok {
			english = cpt.description["C"]
		}
		if english {
			v.add(nil, "untranslated-description-missing")
		}
	}
	if cpt.homepage == "" && kind != "generic" && kind != "localization" && !unknownKind {
		v.add(nil, "url-homepage-missing")
	}
	id := ""
	if cpt.id != nil {
		id = *cpt.id
	}
	switch kind {
	case "desktop-application":
		entries := len(cpt.launchables["desktop-id"])
		if !contains(cpt.icons, "stock") {
			if entries == 0 {
				if strings.HasSuffix(id, ".desktop") {
					v.add(nil, "desktop-app-launchable-omitted")
				} else {
					v.add(nil, "desktop-app-launchable-missing")
				}
			}
		} else {
			if len(cpt.categories) == 0 {
				v.add(nil, "app-categories-missing")
			}
			if entries == 0 {
				v.add(nil, "desktop-app-launchable-omitted")
			}
		}
	case "console-application":
		if !cpt.provided["binary"] {
			v.add(nil, "console-app-no-binary")
		}
	case "web-application":
		if len(cpt.launchables["url"]) == 0 {
			v.add(nil, "web-app-no-url-launchable")
		}
		if len(cpt.icons) == 0 {
			v.add(nil, "web-app-no-icon")
		}
		if len(cpt.categories) == 0 {
			v.add(nil, "web-app-no-category")
		}
	case "font":
		if !cpt.provided["font"] {
			v.add(nil, "font-no-font-data")
		}
	case "driver":
		if !cpt.provided["modalias"] {
			v.add(nil, "driver-no-modalias")
		}
	}
	if cpt.extends > 0 {
		if kind != "addon" && kind != "localization" && kind != "repository" && !unknownKind {
			v.add(nil, "extends-not-allowed")
		}
	} else if kind == "addon" {
		v.add(nil, "addon-extends-missing")
	}
	if kind == "localization" {
		if cpt.extends == 0 {
			v.add(nil, "localization-extends-missing")
		}
		if cpt.languages == 0 {
			v.add(nil, "localization-no-languages")
		}
	}
	if kind == "service" && len(cpt.launchables["service"]) == 0 {
		v.add(nil, "service-no-service-launchable")
	}
	if kind == "runtime" {
		if !strings.HasPrefix(cpt.projectLicense, "LicenseRef") {
			v.add(nil, "runtime-project-license-no-ref")
		}
		if len(cpt.provided) == 0 {
			v.add(nil, "runtime-no-provides")
		}
	}
	if mode == "metainfo" {
		for _, s := range cpt.suggested {
			if s != "upstream" {
				v.add(nil, "metainfo-suggestion-type-invalid", s)
			}
		}
	}
	if len(cpt.categories) > 0 {
		valid := false
		for _, c := range cpt.categories {
			if !isCategory(c) {
				v.add(nil, "category-invalid", c)
			} else if !categoryIsBad(c) {
				valid = true
			}
		}
		if !valid {
			v.add(nil, "all-categories-ignored")
		}
	}
	for _, c := range cpt.captions {
		if len(c) > 100 {
			v.add(nil, "screenshot-caption-too-long", c)
		}
	}
	if len(cpt.versions) > 0 {
		previous := cpt.versions[0]
		for _, version := range cpt.versions[1:] {
			if version == "" || previous == "" {
				continue
			}
			if vercmp(previous, version) < 0 {
				v.add(nil, "releases-not-in-order", previous+" << "+version)
			}
			previous = version
		}
	} else if kind == "desktop-application" || kind == "console-application" {
		v.add(nil, "releases-info-missing")
	}
	if cpt.contentRatings == 0 && !cpt.merge && isApp {
		v.add(nil, "content-rating-missing")
	}
	if !found["developer"] {
		v.add(nil, "developer-info-missing")
	}
}
