package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	componentKinds = wordSet(`generic desktop-application console-application web-application addon font codec
		inputmethod firmware driver localization service repository operating-system icon-theme runtime`)
	urlKinds        = wordSet("homepage bugtracker faq help donation translate contact vcs-browser contribute")
	launchableKinds = wordSet("desktop-id service cockpit-manifest url")
	bundleKinds     = wordSet("package flatpak manifold appimage snap tarball cabinet linglong sysupdate limba")
	controlKinds    = wordSet("pointing keyboard console touch gamepad voice vision tv-remote tablet")
	internetKinds   = wordSet("always offline-only first-run")
	compareKinds    = wordSet("eq ne gt lt ge le == != >> << >= <=")
	relationItems   = wordSet("id modalias kernel memory firmware control display_length hardware internet")
	contentValues   = []string{"none", "mild", "moderate", "intense"}

	// Names AppStream 1.2.4 knows, anywhere in a document. A known name in the
	// wrong place is reported; a name that is not in here is ignored.
	knownElements = wordSet(`
		component components application id pkgname source_pkgname name summary description icon url
		categories category keywords keyword mimetypes mimetype provides requires recommends supports
		replaces extends screenshots screenshot image video caption metadata_license project_license
		project_group developer developer_name compulsory_for_desktop releases release languages lang
		launchable bundle translation suggests custom value content_rating content_attribute agreement
		agreement_section agreement_review reviews review name_variant_suffix tags tag branding color
		references doi citation_cff registry p li ul ol heading em code artifacts artifact location
		checksum size filename issues issue library binary font modalias firmware python3 dbus
		mediatype kernel memory control display_length hardware internet metadata kudos update_contact
		_asi_scope _asi_origin _asi_branch`)
	knownAttributes = wordSet(`
		lang type version compare side id date timestamp date_eol urgency url platform bundle width
		height scale environment codec container name key namespace percentage priority merge
		scheme_preference schema_preference bandwidth_mbitps`)
)

// reportUnknown makes what AppStream has never heard of be reported.
var reportUnknown bool

// unknown tells whether this is something AppStream has never heard of, so to
// be ignored.
func unknown(name string, known map[string]bool) bool {
	return !reportUnknown && name != "" && !known[name]
}

func unknownValue(name string) bool { return unknown(name, nil) }

func unknownElement(name string) bool { return unknown(name, knownElements) }

func isDigit(c rune) bool { return c >= '0' && c <= '9' }
func isUpper(c rune) bool { return c >= 'A' && c <= 'Z' }
func isAlpha(c rune) bool { return c >= 'a' && c <= 'z' || isUpper(c) }
func isAlnum(c rune) bool { return isDigit(c) || isAlpha(c) }
func isPunct(c rune) bool { return c >= '!' && c <= '~' && !isAlnum(c) }

func startsDigit(s string) bool { return s != "" && isDigit(rune(s[0])) }

func hasUpper(s string) bool { return strings.IndexFunc(s, isUpper) >= 0 }

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

var strtollRe = regexp.MustCompile(`^[ \t\n\r\f\v]*([+-]?)([0-9]+)`)

// strtoll is g_ascii_strtoll(): the value and the unparsed rest.
func strtoll(s string) (int64, string) {
	m := strtollRe.FindStringSubmatch(s)
	if m == nil {
		return 0, s
	}
	v, err := strconv.ParseInt(m[1]+m[2], 10, 64)
	if err != nil {
		v = math.MaxInt64
		if m[1] == "-" {
			v = math.MinInt64
		}
	}
	return v, s[len(m[0]):]
}

func verifyInteger(s string, minimum int64) bool {
	if s == "" {
		return false
	}
	v, rest := strtoll(s)
	return rest == "" && v >= minimum
}

var langSplitRe = regexp.MustCompile(`^([^.@]*)[^@]*(@?)([^.]*)`)

// langMatch is the translation an element is read as: "C", "en", "en-other"
// (some other English one) or "" when it is not read at all.
func langMatch(n *node) string {
	lang, ok := n.prop("lang")
	if !ok {
		return "C"
	}
	primary := lang
	if i := strings.IndexAny(lang, "-_.@"); i >= 0 {
		primary = lang[:i]
	}
	if asciiLower(primary) != "en" {
		return ""
	}
	m := langSplitRe.FindStringSubmatch(lang)
	subtags := strings.FieldsFunc(m[1], func(r rune) bool { return r == '-' || r == '_' })
	modifier := m[3]
	if len(subtags) == 1 && (modifier == "" || asciiLower(modifier) == "euro") && len(lang) < 64 {
		return "en"
	}
	return "en-other"
}

func isCategory(name string) bool { return strings.HasPrefix(name, "X-") || dataCategories[name] }

func categoryIsBad(name string) bool {
	switch name {
	case "GTK", "Qt", "KDE", "GNOME", "Motif", "Java", "GUI", "Application", "XFCE", "DDE":
		return true
	}
	return strings.HasPrefix(name, "X-") || strings.HasPrefix(name, "x-")
}

// ---------------------------------------------------------------- SPDX

func spdxIsLicense(id string) bool {
	return id != "" && (strings.HasPrefix(id, "LicenseRef-") || dataSPDX[id])
}

var spdxAliases = map[string]string{"CC0": "CC0-1.0", "CC-BY": "CC-BY-3.0", "CC-BY-SA": "CC-BY-SA-3.0",
	"GFDL": "GFDL-1.3", "GPL-2": "GPL-2.0", "GPL-3": "GPL-3.0", "proprietary": "LicenseRef-proprietary"}

var spdxOperators = map[string]string{"and": "&", "AND": "&", "or": "|", "OR": "|", "with": "^", "WITH": "^"}

func spdxTokenize(license string) []string {
	var tokens, literal []string
	var collect strings.Builder
	isLiteral := false
	flush := func() {
		if len(literal) > 0 {
			tokens = append(tokens, strings.Join(literal, " "))
			literal = nil
		}
	}
	add := func(t ...string) {
		flush()
		tokens = append(tokens, t...)
		isLiteral = false
	}
	drop := func() {
		word := collect.String()
		collect.Reset()
		if word == "" {
			return
		}
		if !strings.HasPrefix(word, "LicenseRef-") {
			for _, s := range [][2]string{{"-only", ""}, {"-or-later", "+"}} {
				if strings.HasSuffix(word, s[0]) {
					base := strings.TrimSuffix(word, s[0])
					if !(spdxIsLicense(word) && !spdxIsLicense(base)) {
						word = base + s[1]
					}
					break
				}
			}
		}
		switch {
		case spdxIsLicense(word) || dataSPDXExc[word]:
			add("@" + word)
		case strings.HasSuffix(word, "+") && spdxIsLicense(word[:len(word)-1]):
			add("@"+word[:len(word)-1], "+")
		case spdxAliases[word] != "":
			add("@" + spdxAliases[word])
		case spdxOperators[word] != "":
			add(spdxOperators[word])
		default:
			if !isLiteral {
				flush()
			}
			literal = append(literal, word)
			isLiteral = true
		}
	}
	for i := 0; i < len(license); i++ {
		switch c := license[i]; c {
		case '(', ')':
			drop()
			add(string(c))
		case ' ':
			drop()
		default:
			collect.WriteByte(c)
		}
	}
	drop()
	flush()
	return tokens
}

func spdxValidTokens(tokens []string) bool {
	pos, depth, n := 0, 0, len(tokens)
	expectOperand := true
	for pos < n {
		t := tokens[pos]
		if expectOperand {
			if t == "(" {
				depth++
				pos++
				continue
			}
			if !strings.HasPrefix(t, "@") || !(strings.HasPrefix(t, "@LicenseRef-") || dataSPDX[t[1:]]) {
				return false
			}
			pos++
			if pos < n && tokens[pos] == "+" {
				pos++
			}
			if pos < n && tokens[pos] == "^" {
				pos++
				if pos >= n || !strings.HasPrefix(tokens[pos], "@") || !dataSPDXExc[tokens[pos][1:]] {
					return false
				}
				pos++
			}
			expectOperand = false
			continue
		}
		switch {
		case t == "&" || t == "|":
			expectOperand = true
		case t == ")" && depth > 0:
			depth--
		default:
			return false
		}
		pos++
	}
	return !expectOperand && depth == 0
}

func spdxValidExpression(s string) bool {
	if s == "" {
		return false
	}
	if s == "NONE" || s == "NOASSERTION" {
		return true
	}
	return spdxValidTokens(spdxTokenize(s))
}

var metadataLicenses = wordSet(`@FSFAP @MIT @0BSD @CC0-1.0 @CC-BY-3.0 @CC-BY-4.0 @CC-BY-SA-3.0 @CC-BY-SA-4.0
	@GFDL-1.1 @GFDL-1.2 @GFDL-1.3 @BSL-1.0 @FTL @FSFUL & | +`)

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func spdxIsMetadataLicense(s string) bool {
	if !spdxValidExpression(s) {
		return false
	}
	tokens := spdxTokenize(s)
	if contains(tokens, "(") || contains(tokens, ")") {
		return false
	}
	requiresAll := true
	good, bad := 0, 0
	for _, t := range tokens {
		switch {
		case t == "+":
		case t == "|":
			requiresAll = false
		case t == "&":
			requiresAll = true
		case metadataLicenses[t]:
			good++
		default:
			bad++
		}
	}
	return !requiresAll && good > 0 || requiresAll && bad == 0
}

func isLiteralToken(t string) bool {
	switch t {
	case "&", "|", "+", "^", "(", ")":
		return false
	}
	return !strings.HasPrefix(t, "@")
}

func anyLiteral(tokens []string) bool {
	for _, t := range tokens {
		if isLiteralToken(t) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- versions

type span struct {
	s      string
	i, end int
}

func at(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return 0
}

func verNumber(x string, i int, y string, j int) (int, int, int) {
	if at(x, i) == 0 && at(y, j) == 0 {
		return 0, i, j
	}
	for at(x, i) == '0' {
		i++
	}
	for at(y, j) == '0' {
		j++
	}
	res := 0
	for isDigit(rune(at(x, i))) && isDigit(rune(at(y, j))) {
		if res == 0 && x[i] != y[j] {
			res = 1
			if x[i] < y[j] {
				res = -1
			}
		}
		i++
		j++
	}
	if isDigit(rune(at(x, i))) {
		res = 1
	} else if isDigit(rune(at(y, j))) {
		res = -1
	}
	return res, i, j
}

func verPart(p, q span) int {
	x, i, iend := p.s, p.i, p.end
	y, j, jend := q.s, q.i, q.end
	for i < iend || j < jend {
		for !isDigit(rune(at(x, i))) || !isDigit(rune(at(y, j))) {
			c, d := at(x, i), at(y, j)
			aPast, bPast := i >= iend, j >= jend
			switch {
			case aPast && bPast:
				return 0
			case c == d && !aPast && !bPast:
			case c == '~' || d == '~':
				if c == '~' {
					return -1
				}
				return 1
			case aPast && d == '0' || bPast && c == '0':
				r, _, _ := verNumber(x, i, y, j)
				return r
			case aPast:
				return -1
			case bPast:
				return 1
			case isDigit(rune(c)) != isDigit(rune(d)):
				if isDigit(rune(c)) {
					return -1
				}
				return 1
			case isAlpha(rune(c)) != isAlpha(rune(d)):
				if isAlpha(rune(c)) {
					return -1
				}
				return 1
			case int8(c) < int8(d):
				return -1
			default:
				return 1
			}
			i++
			j++
		}
		var res int
		res, i, j = verNumber(x, i, y, j)
		if res != 0 || i >= iend && j >= jend {
			return res
		}
	}
	return 0
}

// vercmp is as_vercmp_simple()
func vercmp(a, b string) int {
	if a != b && a[0] != b[0] && len(a) > 1 && len(b) > 1 && a[1] == ':' && b[1] == ':' {
		if int8(a[0]) < int8(b[0]) {
			return -1
		}
		return 1
	}
	if a == b {
		return 0
	}
	parse := func(v string) (epoch string, has bool, version, revision span) {
		start := 0
		if colon := strings.IndexByte(v, ':'); colon >= 0 {
			epoch, has, start = v, true, colon+1
		}
		dash := strings.LastIndexByte(v[start:], '-')
		if dash < 0 {
			return epoch, has, span{v, start, len(v)}, span{"0", 0, 1}
		}
		dash += start
		return epoch, has, span{v, start, dash}, span{v, dash + 1, len(v)}
	}
	ea, ha, va, ra := parse(a)
	eb, hb, vb, rb := parse(b)
	res := 0
	if ha || hb {
		res, _, _ = verNumber(ea, 0, eb, 0)
	}
	if res == 0 {
		res = verPart(va, vb)
	}
	if res == 0 {
		res = verPart(ra, rb)
	}
	return res
}

// ---------------------------------------------------------------- dates, URLs

func validDate(year, month, day int64) bool {
	if year < 1 || year > 9999 || month < 1 || month > 12 {
		return false
	}
	days := []int64{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[month-1]
	if month == 2 && year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		days = 29
	}
	return day >= 1 && day <= days
}

var (
	iso8601Re = regexp.MustCompile(`^(?:([0-9]{4})-([0-9]{2})-([0-9]{2})|([0-9]{4})([0-9]{2})([0-9]{2})` +
		`|([0-9]{4})-?([0-9]{3})|([0-9]{4})-?W([0-9]{2})-?([0-9]))` +
		`T([0-9]{2})(?:([0-9]{2})([0-9]{2})|:([0-9]{2}):([0-9]{2}))(?:[.,][0-9]+)?` +
		`(?:Z|[+-]([0-9]{2})(?::?([0-9]{2}))?)?$`)
	scanDateRe = regexp.MustCompile(`^[ \t\n\r\f\v]*([+-]?[0-9]+)-[ \t\n\r\f\v]*([+-]?[0-9]+)-` +
		`[ \t\n\r\f\v]*([+-]?[0-9]+)`)
)

func validISO8601(s string) bool {
	if strings.Contains(s, "T") {
		if m := iso8601Re.FindStringSubmatch(s); m != nil {
			var g [19]int64
			for i := 1; i < len(m); i++ {
				g[i], _ = strconv.ParseInt(m[i], 10, 64)
			}
			var ok bool
			switch {
			case m[1] != "":
				ok = validDate(g[1], g[2], g[3])
			case m[4] != "":
				ok = validDate(g[4], g[5], g[6])
			case m[7] != "":
				days := int64(365)
				if validDate(g[7], 2, 29) {
					days = 366
				}
				ok = g[7] >= 1 && g[8] >= 1 && g[8] <= days
			default:
				ok = g[9] >= 1 && g[10] >= 1 && g[10] <= 53 && g[11] >= 1 && g[11] <= 7
			}
			minute, second := g[13]+g[15], g[14]+g[16] // one of the two forms
			if ok && g[12] <= 23 && minute <= 59 && second <= 60 && g[17] <= 24 && g[18] <= 59 {
				return true
			}
		}
	}
	// sscanf (date, "%u-%u-%u")
	m := scanDateRe.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	var v [3]int64
	for i, t := range m[1:] {
		if len(t) >= 30 {
			continue
		}
		var n uint32
		negative := t[0] == '-'
		for _, c := range strings.TrimLeft(t, "+-") {
			n = n*10 + uint32(c-'0')
		}
		if negative {
			n = -n
		}
		v[i] = int64(n)
	}
	return validDate(v[0], v[1], v[2])
}

var (
	curlSchemes = wordSet(`dict file ftp ftps gopher gophers http https imap imaps ldap ldaps mqtt pop3 pop3s
		rtmp rtmpe rtmps rtmpt rtmpte rtmpts rtsp scp sftp smb smbs smtp smtps telnet tftp ws wss`)
	schemeRe  = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.\-]{0,39}):`)
	ipv6Re    = regexp.MustCompile(`^\[[0-9A-Fa-f:.]*(?:%[0-9A-Za-z._~\-]+)?\](.*)$`)
	percentRe = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)
	portRe    = regexp.MustCompile(`^[0-9]+$`)
)

// isURLFormat is roughly what libcurl's curl_url_set() accepts.
func isURLFormat(url string) bool {
	for i := 0; i < len(url); i++ {
		if url[i] <= ' ' || url[i] == 0x7f {
			return false
		}
	}
	m := schemeRe.FindStringSubmatch(url)
	if m == nil || !curlSchemes[strings.ToLower(m[1])] {
		return false
	}
	rest := url[len(m[0]):]
	if strings.ToLower(m[1]) == "file" {
		return strings.HasPrefix(rest, "/")
	}
	slashes := len(rest) - len(strings.TrimLeft(rest, "/"))
	if slashes < 1 || slashes > 3 {
		return false
	}
	authority := rest[slashes:]
	if i := strings.IndexAny(authority, "/?#"); i >= 0 {
		authority = authority[:i]
	}
	if i := strings.IndexByte(authority, '@'); i >= 0 {
		authority = authority[i+1:]
	}
	var host, port string
	if strings.HasPrefix(authority, "[") {
		a := ipv6Re.FindStringSubmatch(authority)
		if a == nil || a[1] != "" && a[1][0] != ':' {
			return false
		}
		host = "ipv6"
		if a[1] != "" {
			port = a[1][1:]
		}
	} else {
		host = authority
		if i := strings.IndexByte(authority, ':'); i >= 0 {
			host, port = authority[:i], authority[i+1:]
		}
		host = percentRe.ReplaceAllStringFunc(host, func(e string) string {
			b, _ := strconv.ParseUint(e[1:], 16, 8)
			return string([]byte{byte(b)})
		})
	}
	if port != "" {
		if !portRe.MatchString(port) || len(strings.TrimLeft(port, "0")) > 5 {
			return false
		}
		if n, _ := strconv.Atoi(port); n > 65535 {
			return false
		}
	}
	if host == "" {
		return false
	}
	for i := 0; i < len(host); i++ {
		if host[i] <= ' ' || strings.IndexByte("\x7f/:#?!@{}[]\\$'\"^`*<>=;,+&()%", host[i]) >= 0 {
			return false
		}
	}
	return true
}

func hasHyperlink(s string) bool {
	for _, scheme := range []string{"https://", "http://", "ftp://"} {
		if i := strings.Index(s, scheme); i >= 0 && !strings.HasPrefix(s[i+len(scheme):], " ") {
			return true
		}
	}
	return false
}

func isWebURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "ftp://")
}

func sanitizeTextSpaces(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strip(lines[i])
	}
	return strip(strings.Join(lines, " "))
}

func externIDValid(s, extra string) bool {
	if s == "" || !isAlnum(rune(s[0])) {
		return false
	}
	for _, c := range s {
		if !isAlnum(c) && !strings.ContainsRune(extra, c) {
			return false
		}
	}
	return true
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }
