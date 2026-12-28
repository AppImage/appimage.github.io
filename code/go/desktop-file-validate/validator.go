package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

const (
	mainGroup   = "Desktop Entry"
	kdeGroup    = "KDE Desktop Entry"
	actionGroup = "Desktop Action "
)

type entry struct{ key, value string }

// orderedSet keeps the order of insertion, for stable messages
type orderedSet struct {
	items []string
	has   map[string]bool
}

func (s *orderedSet) add(item string) {
	if s.has == nil {
		s.has = map[string]bool{}
	}
	if !s.has[item] {
		s.has[item] = true
		s.items = append(s.items, item)
	}
}

type validator struct {
	options
	name string
	out  io.Writer

	utf8Warning, crError  bool
	haveGroup             bool
	currentGroup          string
	groups                map[string][]entry
	currentKeys           map[string]string
	mainGroup             string
	entryType, typeString string
	showIn                bool
	typeKeys              map[string][]string
	interfaces            map[string]bool
	actionValues          orderedSet
	actionGroups          orderedSet
	fatal                 bool
	dbusActivatable       bool
}

func validateFile(name string, opt options, out io.Writer) bool {
	v := &validator{options: opt, name: name, out: out,
		groups: map[string][]entry{}, typeKeys: map[string][]string{}, interfaces: map[string]bool{}}

	data, err := os.ReadFile(name)
	switch {
	case err != nil:
		var errno syscall.Errno
		text := err.Error()
		if errors.As(err, &errno) && errno.Error() != "" {
			text = strings.ToUpper(errno.Error()[:1]) + errno.Error()[1:]
		}
		v.error("while reading the file: %s\n", text)
	case len(data) == 0:
		v.error("file is empty\n")
	default:
		v.parse(string(data))
	}

	if v.mainGroup != "" {
		v.validateRequiredKeys(v.mainGroup, desktopRequired)
		v.validateTypeKeys()
	}
	v.validateActions()
	v.validateFilename()
	return !v.fatal
}

// Messages

func (v *validator) report(color, level, format string, args []any) {
	name, reset := v.name, ""
	if v.colors {
		name, reset = "\033[4m"+name, "\033[0m"
		level = color + level
	}
	fmt.Fprintf(v.out, "%s%s: %s%s: %s", name, reset, level, reset, fmt.Sprintf(format, args...))
}

func (v *validator) error(format string, args ...any) {
	v.fatal = true
	v.report("\033[31m", "error", format, args)
}

func (v *validator) futureError(format string, args ...any) {
	v.report("\033[31m", "error", "(will be fatal in the future): "+format, args)
}

func (v *validator) warning(format string, args ...any) {
	v.report("\033[35m", "warning", format, args)
}

func (v *validator) hint(format string, args ...any) {
	if !v.noHints {
		v.report("\033[33m", "hint", format, args)
	}
}

func (v *validator) where(key, value string) string {
	return fmt.Sprintf("value \"%s\" for key \"%s\" in group \"%s\"", value, key, v.currentGroup)
}

// Characters

// firstControl returns the first control character in s, or ""
func firstControl(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] == 0x7f {
			return s[i : i+1]
		}
	}
	return ""
}

func isUTF8(s string) bool { return utf8.ValidString(s) && !strings.Contains(s, "\x00") }

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func keyIsValid(key string) bool {
	for i := 0; i < len(key); i++ {
		if !isAlnum(key[i]) && key[i] != '-' {
			return false
		}
	}
	return true
}

// extractLocale splits "Key[locale]"; ok is false for an invalid key name
func extractLocale(full string) (key, locale string, localized, ok bool) {
	start := strings.LastIndexByte(full, '[')
	if start < 0 {
		return full, "", false, keyIsValid(full)
	}
	suffix := full[start:]
	if !keyIsValid(full[:start]) || len(suffix) <= 2 || suffix[len(suffix)-1] != ']' {
		return "", "", false, false
	}
	// As the original, this does not look at the last character before "]"
	for i := 1; i < len(suffix)-2; i++ {
		if c := suffix[i]; !isAlnum(c) && !strings.ContainsRune("-_.@", rune(c)) {
			return "", "", false, false
		}
	}
	return full[:start], suffix[1 : len(suffix)-1], true, true
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// splitList is g_strsplit(): no element at all for an empty string
func splitList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ";")
}

// listItems are the elements of a list, without the empty one after the last ';'
func listItems(s string) []string {
	items := splitList(s)
	if n := len(items); n > 0 && items[n-1] == "" {
		items = items[:n-1]
	}
	return items
}

// Keys

func (v *validator) validateValueType(kind, key, locale string, localized bool, value string) bool {
	switch kind {
	case "s":
		if firstControl(value) != "" {
			v.error("value \"%s\" for string key \"%s\" in group \"%s\" contains invalid characters, "+
				"string values may contain all ASCII characters except for control characters\n",
				value, key, v.currentGroup)
			return false
		}
	case "b":
		if value != "true" && value != "false" && value != "0" && value != "1" {
			v.error("value \"%s\" for boolean key \"%s\" in group \"%s\" contains invalid characters, "+
				"boolean values must be \"false\" or \"true\"\n", value, key, v.currentGroup)
			return false
		}
		if !v.noDeprecated && (value == "0" || value == "1") {
			v.warning("boolean key \"%s\" in group \"%s\" has value \"%s\", which is deprecated: "+
				"boolean values should be \"false\" or \"true\"\n", key, v.currentGroup, value)
		}
	case "sl", "rl":
		if bad := firstControl(value); bad != "" {
			word := "string"
			if kind == "rl" {
				word = "regexp"
			}
			v.error("value \"%s\" for %s list key \"%s\" in group \"%s\" contains invalid character '%s', "+
				"%s list values may contain all ASCII characters except for control characters\n",
				value, word, key, v.currentGroup, bad, word)
			return false
		}
	default: // ls, lsl
		localeKey := key
		if localized {
			localeKey = key + "[" + locale + "]"
		}
		if !isUTF8(value) {
			what := "locale string"
			if kind == "lsl" {
				what = "locale string list"
			}
			v.error("value \"%s\" for %s key \"%s\" in group \"%s\" contains invalid UTF-8 characters, "+
				"%s values should be encoded in UTF-8\n", value, what, localeKey, v.currentGroup, what)
			return false
		}
		if _, present := v.currentKeys[key]; !present {
			v.error("key \"%s\" in group \"%s\" is a localized key, but there is no non-localized key \"%s\"\n",
				localeKey, v.currentGroup, key)
			return false
		}
	}
	return true
}

func (v *validator) validateKey(e entry, definitions map[string]keyDef) {
	key, locale, localized, _ := extractLocale(e.key)
	def, known := definitions[key]
	if !known {
		return // Unknown keys are ignored (the original: an error without "X-")
	}
	if def.kind != "ls" && def.kind != "lsl" && localized {
		if !strings.HasPrefix(key, "X-") {
			v.error("file contains key \"%s\" in group \"%s\", but \"%s\" is not defined as a locale string\n",
				e.key, v.currentGroup, key)
		}
		return
	}
	if def.deprecated && !v.noDeprecated {
		v.warning("key \"%s\" in group \"%s\" is deprecated\n", e.key, v.currentGroup)
	}
	if def.kde && v.warnKDE {
		v.warning("key \"%s\" in group \"%s\" is a reserved key for KDE\n", e.key, v.currentGroup)
	}
	if strings.HasPrefix(key, "X-") {
		return
	}
	if v.validateValueType(def.kind, key, locale, localized, e.value) && def.handle != nil {
		def.handle(v, e.key, e.value)
	}
}

// Groups

func (v *validator) validateKeysForCurrentGroup() {
	group := v.currentGroup
	entries := v.groups[group]
	v.currentKeys = map[string]string{}
	count := map[string]int{}
	for _, e := range entries {
		v.currentKeys[e.key] = e.value
		count[e.key]++
	}

	for _, e := range entries {
		_, _, _, ok := extractLocale(e.key)
		if !ok {
			v.error("file contains key \"%s\" in group \"%s\", but key names must contain only the characters "+
				"A-Za-z0-9- (they may have a \"[LOCALE]\" postfix)\n", e.key, group)
		}
		if count[e.key] > 1 {
			delete(count, e.key)
			v.error("file contains multiple keys named \"%s\" in group \"%s\"\n", e.key, group)
		}
		if !ok {
			continue
		}
		if group == mainGroup || group == kdeGroup {
			v.validateKey(e, desktopKeys)
		} else if strings.HasPrefix(group, actionGroup) {
			v.validateKey(e, actionKeys)
		}
	}

	v.currentKeys = nil
	v.showIn = false
}

func (v *validator) validateGroupName(group string) {
	switch {
	case firstControl(group) != "" || strings.ContainsAny(group, "[]"):
		v.error("file contains group \"%s\", but group names may contain all ASCII characters "+
			"except for [ and ] and control characters\n", group)
	case strings.HasPrefix(group, "X-"):
	case group == mainGroup:
		if v.mainGroup == kdeGroup {
			v.warning("file contains groups \"%s\" and \"%s\", which play the same role\n", kdeGroup, mainGroup)
		}
		v.mainGroup = mainGroup
	case group == kdeGroup:
		if v.warnKDE || !v.noDeprecated {
			v.warning("file contains group \"%s\", which is deprecated in favor of \"%s\"\n", group, mainGroup)
		}
		if v.mainGroup == mainGroup {
			v.warning("file contains groups \"%s\" and \"%s\", which play the same role\n", mainGroup, kdeGroup)
		}
		v.mainGroup = kdeGroup
	case strings.HasPrefix(group, actionGroup):
		if action := group[len(actionGroup):]; !keyIsValid(action) {
			v.error("file contains group \"%s\", which has an invalid action identifier, "+
				"only alphanumeric characters and '-' are allowed\n", group)
		} else {
			v.actionGroups.add(action)
		}
	case !v.interfaces[group]:
		v.error("file contains group \"%s\", but groups extending the format should start with \"X-\"\n", group)
	}
}

func (v *validator) validateRequiredKeys(group string, required []string) {
	present := map[string]bool{}
	for _, e := range v.groups[group] {
		present[e.key] = true
	}
	for _, key := range required {
		if !present[key] {
			v.error("required key \"%s\" in group \"%s\" is not present\n", key, group)
		}
	}
	if v.entryType == "Application" && !present["Exec"] {
		if !v.dbusActivatable {
			v.error("key \"Exec\" in group \"%s\" is required if key \"DBusActivatable\" is not set to true "+
				"in the main desktop entry group.\n", group)
		} else {
			v.warning("key \"Exec\" in group \"%s\" should be specified for compatibility with "+
				"implementations that do not understand key \"DBusActivatable\".\n", group)
		}
	}
}

func (v *validator) validateTypeKeys() {
	if v.entryType == "" {
		return
	}
	// Directory, Service and ServiceType allow none of these
	for _, typeName := range []string{"Application", "Link", "FSDevice", "MimeType"} {
		if typeName == v.entryType {
			continue
		}
		for _, key := range v.typeKeys[typeName] {
			v.error("key \"%s\" is present in group \"%s\", but the type is \"%s\" while this key is only "+
				"valid for type \"%s\"\n", key, v.mainGroup, v.typeString, typeName)
		}
	}
}

func (v *validator) validateActions() {
	for _, action := range v.actionValues.items {
		if v.actionGroups.has[action] {
			v.validateRequiredKeys(actionGroup+action, actionRequired)
		}
	}
	for _, action := range v.actionValues.items {
		if !v.actionGroups.has[action] {
			v.error("action \"%s\" is defined, but there is no matching \"%s%s\" group\n",
				action, actionGroup, action)
		}
	}
	for _, action := range v.actionGroups.items {
		if !slices.Contains(v.actionValues.items, action) {
			v.error("action group \"%s%s\" exists, but there is no matching action \"%s\"\n",
				actionGroup, action, action)
		}
	}
}

func (v *validator) validateFilename() {
	switch {
	case v.entryType == "Directory":
		if !strings.HasSuffix(v.name, ".directory") {
			v.error("file is of type \"Directory\", but filename does not have a .directory extension\n")
		}
	case strings.HasSuffix(v.name, ".kdelnk"):
		if v.warnKDE || !v.noDeprecated {
			v.warning("filename has a .kdelnk extension, which is deprecated in favor of .desktop\n")
		}
	case !strings.HasSuffix(v.name, ".desktop"):
		v.error("filename does not have a .desktop extension\n")
	}
}

// Lines

func (v *validator) parseLine(line string) {
	if !v.utf8Warning && !isUTF8(line) {
		v.warning("file contains lines that are not UTF-8 encoded. There is no guarantee the validator " +
			"will correctly work.\n")
		v.utf8Warning = true
	}
	line, _, _ = strings.Cut(line, "\x00") // A C string ends at the first NUL

	if line != "" && isSpace(line[0]) {
		v.error("line \"%s\" starts with a space. Comment, group and key-value lines should not start "+
			"with a space. The validation will continue, with the leading spaces ignored.\n", line)
		line = strings.TrimLeft(line, space)
	}
	if line == "" || line[0] == '#' {
		return
	}

	chomped := strings.TrimRight(line, space)
	if chomped[0] == '[' && chomped[len(chomped)-1] == ']' {
		if chomped != line {
			v.error("line \"%s\" ends with a space, but looks like a group. The validation will continue, "+
				"with the trailing spaces ignored.\n", line)
		}
		group := ""
		if len(chomped) > 1 {
			group = chomped[1 : len(chomped)-1]
		}
		if !v.haveGroup && group != mainGroup && group != kdeGroup {
			v.error("first group is not \"%s\"\n", mainGroup)
		}
		if v.haveGroup && v.currentGroup != group {
			v.validateKeysForCurrentGroup()
		}
		if _, seen := v.groups[group]; seen {
			v.error("file contains multiple groups named \"%s\", but multiple groups may not have "+
				"the same name\n", group)
		} else {
			v.validateGroupName(group)
			v.groups[group] = nil
		}
		v.currentGroup, v.haveGroup = group, true
		return
	}

	if key, value, found := strings.Cut(line, "="); found && key != "" {
		if !v.haveGroup {
			v.error("file contains entry \"%s\" before the first group, but only comments are accepted "+
				"before the first group\n", line)
		} else {
			v.groups[v.currentGroup] = append(v.groups[v.currentGroup],
				entry{strings.TrimRight(key, space), strings.TrimLeft(value, space)})
		}
		return
	}

	v.error("file contains line \"%s\", which is not a comment, a group or an entry\n", line)
}

func (v *validator) parse(data string) {
	// A carriage return is an error and ends a line like a line feed
	start := 0
	for i := 0; i < len(data); i++ {
		c := data[i]
		if c != '\n' && c != '\r' {
			continue
		}
		line := data[start:i]
		start = i + 1
		if c == '\r' && !v.crError {
			first, _, _ := strings.Cut(line, "\x00")
			v.error("file contains at least one line ending with a carriage return, while lines should "+
				"only be separated by a line feed character. First such line is: \"%s\"\n", first)
			v.crError = true
		}
		if line != "" {
			v.parseLine(line)
		}
	}
	if start < len(data) {
		v.parseLine(data[start:])
	}
	if v.haveGroup {
		v.validateKeysForCurrentGroup()
	}
}
