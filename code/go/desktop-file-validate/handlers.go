package main

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// The handlers of the values of particular keys; key includes the locale

var versions = []string{"1.0", "1.1", "1.2", "1.3", "1.4", "1.5",
	"0.9.3", "0.9.4", "0.9.5", "0.9.6", "0.9.7", "0.9.8"}

func (v *validator) handleType(key, value string) {
	t, known := types[value]
	if !known {
		v.entryType = ""
		v.error("%s is not a registered type value (\"Application\", \"Link\" and \"Directory\")\n",
			v.where(key, value))
		return
	}
	if t.kde && v.warnKDE {
		v.warning("%s is a reserved value for KDE\n", v.where(key, value))
	}
	if t.deprecated && !v.noDeprecated {
		v.warning("%s is deprecated\n", v.where(key, value))
	}
	v.entryType, v.typeString = value, value
}

func (v *validator) handleVersion(key, value string) {
	if !slices.Contains(versions, value) {
		v.error("%s is not a known version\n", v.where(key, value))
	}
}

func (v *validator) handleComment(key, value string) {
	suffix := strings.TrimPrefix(key, "Comment")
	for _, other := range []string{"Name" + suffix, "GenericName" + suffix} {
		if otherValue, present := v.currentKeys[other]; present && asciiLower(value) == asciiLower(otherValue) {
			v.warning("%s looks the same as that of key \"%s\"\n", v.where(key, value), other)
			return
		}
	}
}

func (v *validator) handleIcon(key, value string) {
	switch {
	case strings.HasPrefix(value, "/"):
		if strings.HasSuffix(value, "/") {
			v.error("%s is an absolute path to a directory, instead of being an absolute path to an icon "+
				"or an icon name\n", v.where(key, value))
		}
	case strings.Contains(value, "/"):
		v.error("%s looks like a relative path, instead of being an absolute path to an icon or an "+
			"icon name\n", v.where(key, value))
	case strings.HasSuffix(value, ".png") || strings.HasSuffix(value, ".xpm") || strings.HasSuffix(value, ".svg"):
		v.futureError("%s is an icon name with an extension, but there should be no extension as "+
			"described in the Icon Theme Specification if the value is not an absolute path\n",
			v.where(key, value))
	}
}

func (v *validator) handleShowIn(key, value string) {
	if v.showIn {
		v.error("only one of \"OnlyShowIn\" and \"NotShowIn\" keys may appear in group \"%s\"\n", v.currentGroup)
	}
	v.showIn = true
	seen := map[string]bool{}
	for _, item := range listItems(value) {
		if seen[item] {
			v.warning("%s contains \"%s\" more than once\n", v.where(key, value), item)
			continue
		}
		seen[item] = true
		if !strings.HasPrefix(item, "X-") && !showInRegistered[item] {
			v.error("%s contains an unregistered value \"%s\"; values extending the format should start "+
				"with \"X-\"\n", v.where(key, value), item)
		}
	}
}

func (v *validator) handleExec(key, value string) {
	var fileURI, inQuote, escaped, flag bool
	fail := func(format string, args ...any) {
		v.error("%s "+format+"\n", append([]any{v.where(key, value)}, args...)...)
	}

	for i := 0; i < len(value); i++ {
		c := value[i]
		char := value[i : i+1]
		if flag && !strings.ContainsRune("%fuFUickdDnNvm ", rune(c)) {
			fail("contains an invalid field code \"%%%s\"", char)
			flag = false
			continue
		}
		switch c {
		case '"':
			if inQuote {
				if !escaped {
					inQuote = false
				}
			} else if !escaped {
				inQuote = true
			} else {
				fail("contains an escaped double quote (\\\\\") outside of a quote, but the double quote " +
					"is a reserved character")
			}
			escaped = false
		case '`', '$':
			if !inQuote {
				fail("contains a reserved character '%s' outside of a quote", char)
			} else if !escaped {
				fail("contains a non-escaped character '%s' in a quote, but it should be escaped with two "+
					"backslashes (\"\\\\%s\")", char, char)
			} else {
				escaped = false
			}
		case '\\':
			if i+1 == len(value) {
				fail("ends in an incomplete escape sequence")
			} else {
				i++
				if value[i] == '\\' && inQuote {
					escaped = !escaped
				}
			}
		case '\t', '\n', '\'', '>', '<', '~', '|', '&', ';', '*', '?', '#', '(', ')':
			if !inQuote {
				fail("contains a reserved character '%s' outside of a quote", char)
			}
		case '%':
			flag = !flag
		case 'f', 'u', 'F', 'U':
			if flag {
				if fileURI {
					fail("may contain at most one \"%%f\", \"%%u\", \"%%F\" or \"%%U\" field code")
				}
				fileURI, flag = true, false
			}
		case 'i', 'c', 'k':
			flag = false
		case 'd', 'D', 'n', 'N', 'v', 'm':
			if flag {
				if !v.noDeprecated {
					v.warning("%s contains a deprecated field code \"%%%s\"\n", v.where(key, value), char)
				}
				flag = false
			}
		}
	}

	if inQuote {
		fail("contains a quote which is not closed")
	}
	if flag {
		fail("contains a non-complete field code")
	}
}

func (v *validator) handleDesktopExec(key, value string) {
	v.handleForApplication(key, value)
	v.handleExec(key, value)
}

func (v *validator) warnRelative(key, value string) {
	if !strings.HasPrefix(value, "/") {
		v.warning("%s does not look like an absolute path\n", v.where(key, value))
	}
}

func (v *validator) handlePath(key, value string) {
	v.handleForApplication(key, value)
	v.warnRelative(key, value)
}

func (v *validator) handleDev(key, value string) {
	v.handleForFSDevice(key, value)
	v.warnRelative(key, value)
}

func (v *validator) handleMime(key, value string) {
	v.handleForApplication(key, value)
	seen := map[string]bool{}
	for _, item := range listItems(value) {
		if seen[item] {
			v.warning("%s contains \"%s\" more than once\n", v.where(key, value), item)
			continue
		}
		seen[item] = true
		switch problem, reason := mimeTypeProblem(item); problem {
		case mimeDiscouraged:
			v.warning("%s contains value \"%s\" which is a MIME type that should probably not be used: %s\n",
				v.where(key, value), item, reason)
		case mimeInvalid:
			v.futureError("%s contains value \"%s\" which is an invalid MIME type: %s\n",
				v.where(key, value), item, reason)
		}
	}
}

func (v *validator) handleCategories(key, value string) {
	v.handleForApplication(key, value)
	if value == "" {
		return
	}
	items := listItems(value)
	present := map[string]bool{}
	for _, item := range items {
		if present[item] {
			v.warning("%s contains \"%s\" more than once\n", v.where(key, value), item)
		}
		present[item] = true
	}
	allPresent := func(alternative string) bool {
		for _, c := range splitList(alternative) {
			if !present[c] {
				return false
			}
		}
		return true
	}

	mainCount := 0
	for _, item := range items {
		if strings.HasPrefix(item, "X-") {
			continue
		}
		c, known := categories[item]
		if !known {
			v.error("%s contains an unregistered value \"%s\"; values extending the format should start "+
				"with \"X-\"\n", v.where(key, value), item)
			continue
		}

		if strings.Contains(c.flags, "m") {
			// Not counted if a category that it requires is a main one, too
			covered := false
			for _, alternative := range c.requires {
				for _, r := range splitList(alternative) {
					covered = covered || present[r] && strings.Contains(categories[r].flags, "m")
				}
			}
			if !covered {
				mainCount++
			}
			if mainCount > 1 {
				v.hint("%s contains more than one main category; application might appear more than once "+
					"in the application menu\n", v.where(key, value))
			}
		}
		if strings.Contains(c.flags, "d") && !v.noDeprecated {
			v.warning("%s contains a deprecated value \"%s\"\n", v.where(key, value), item)
		}
		if _, onlyShowIn := v.currentKeys["OnlyShowIn"]; strings.Contains(c.flags, "o") && !onlyShowIn {
			v.error("value item \"%s\" in key \"%s\" in group \"%s\" is a reserved category, so a "+
				"\"OnlyShowIn\" key must be included\n", item, key, v.currentGroup)
		}
		if len(c.requires) > 0 && !slices.ContainsFunc(c.requires, allPresent) {
			v.futureError("value item \"%s\" in key \"%s\" in group \"%s\" requires another category to be "+
				"present among the following categories: %s\n",
				item, key, v.currentGroup, strings.Join(c.requires, ", or "))
		}
		if len(c.suggests) > 0 && !slices.ContainsFunc(c.suggests, allPresent) {
			v.hint("value item \"%s\" in key \"%s\" in group \"%s\" can be extended with another category "+
				"among the following categories: %s\n",
				item, key, v.currentGroup, strings.Join(c.suggests, ", or "))
		}
	}

	if mainCount == 0 {
		v.hint("%s does not contain a registered main category; application might only show up in a "+
			"\"catch-all\" section of the application menu\n", v.where(key, value))
	}
}

func (v *validator) handleKeywords(key, value string) {
	suffix := strings.TrimPrefix(key, "Keywords")
	items := splitList(value)
	for i, item := range items {
		if item == "" {
			if i+1 < len(items) {
				v.error("%s contains an empty keyword\n", v.where(key, value))
				return
			}
			continue
		}
		for _, other := range []string{"Name" + suffix, "GenericName" + suffix} {
			if otherValue, present := v.currentKeys[other]; present && asciiLower(item) == asciiLower(otherValue) {
				v.warning("%s contains keyword \"%s\" which is the same as the value of key \"%s\"\n",
					v.where(key, value), item, other)
			}
		}
	}
}

func (v *validator) handleActions(key, value string) {
	v.handleForApplication(key, value)
	items := splitList(value)
	for i, item := range items {
		if item == "" {
			if i+1 < len(items) {
				v.error("%s contains an empty action\n", v.where(key, value))
				return
			}
			continue
		}
		if v.actionValues.has[item] {
			v.warning("%s contains action \"%s\" more than once\n", v.where(key, value), item)
			continue
		}
		if !keyIsValid(item) {
			v.error("%s contains invalid action identifier \"%s\", only alphanumeric characters and '-' "+
				"are allowed\n", v.where(key, value), item)
			return
		}
		v.actionValues.add(item)
	}
}

// isInterfaceName is g_dbus_is_interface_name()
func isInterfaceName(name string) bool {
	elements := strings.Split(name, ".")
	if len(name) > 255 || len(elements) < 2 {
		return false
	}
	for _, e := range elements {
		if e == "" || e[0] >= '0' && e[0] <= '9' {
			return false
		}
		for i := 0; i < len(e); i++ {
			if !isAlnum(e[i]) && e[i] != '_' {
				return false
			}
		}
	}
	return true
}

func (v *validator) handleImplements(key, value string) {
	// A trailing ";" gives an empty, invalid name, as in the original
	for _, item := range splitList(value) {
		if !isInterfaceName(item) {
			v.error("%s contains an invalid interface name \"%s\"\n", v.where(key, value), item)
			return
		}
		if v.interfaces[item] {
			v.warning("%s contains interface \"%s\" more than once\n", v.where(key, value), item)
			continue
		}
		v.interfaces[item] = true
	}
}

func (v *validator) handleDBusActivatable(key, value string) {
	if value != "true" && value != "1" {
		return
	}
	v.dbusActivatable = true
	base := filepath.Base(v.name)
	if !utf8.ValidString(base) || strings.Count(base, ".") < 2 {
		v.error("DBusActivatable filename must conform to reverse-DNS notation\n")
	}
}

func (v *validator) handleEncoding(key, value string) {
	if value != "UTF-8" && value != "Legacy-Mixed" {
		v.error("%s is not a registered encoding value (\"UTF-8\", and \"Legacy-Mixed\")\n", v.where(key, value))
	}
}

func (v *validator) handleAutostartCondition(key, value string) {
	v.handleForApplication(key, value)
	condition, argument, hasArgument := strings.Cut(value, " ")
	argument = strings.TrimLeft(argument, " ")
	trailing := func() {
		if hasArgument && argument == "" {
			v.warning("%s has trailing space(s)\n", v.where(key, value))
		}
	}

	if condition == "if-exists" || condition == "unless-exists" {
		switch {
		case argument == "":
			v.error("%s does not contain a path to a file to test the condition\n", v.where(key, value))
		case strings.HasPrefix(argument, "/"):
			v.error("%s contains a path \"%s\" that is absolute, while it should be relative "+
				"(to $XDG_CONFIG_HOME)\n", v.where(key, value), argument)
		case argument == ".." || strings.HasPrefix(argument, "../"):
			v.warning("%s contains a path \"%s\" that depends on the value of $XDG_CONFIG_HOME "+
				"(\"..\" should be avoided)\n", v.where(key, value), argument)
		}
		return
	}
	if strings.HasPrefix(condition, "X-") {
		trailing()
		return
	}
	registered, known := autostartConditions[condition]
	if !known {
		if !showInRegistered[condition] {
			v.error("%s contains an unregistered value \"%s\" for the condition; values extending the "+
				"format should start with \"X-\"\n", v.where(key, value), condition)
		}
		trailing()
		return
	}

	matched := false
	for _, first := range registered.firstArgs {
		if hasArgument && strings.HasPrefix(argument, first) {
			if rest := argument[len(first):]; rest == "" || rest[0] == ' ' {
				argument = strings.TrimLeft(rest, " ")
			}
			matched = true
			break
		}
	}
	if len(registered.firstArgs) > 0 && !matched {
		v.error("%s does not contain a valid first argument for condition \"%s\"; valid first arguments "+
			"are: %s\n", v.where(key, value), condition, strings.Join(registered.firstArgs, ", or "))
		return
	}
	if registered.further == 1 {
		if argument == "" {
			v.error("%s is missing a last argument for condition \"%s\"\n", v.where(key, value), condition)
		}
		return
	}
	count := 0
	for _, a := range strings.Split(argument, " ") {
		if a != "" {
			count++
		}
	}
	if d := count - registered.further; d > 0 {
		v.error("%s has %d too many arguments for condition \"%s\"\n", v.where(key, value), d, condition)
	} else if d < 0 {
		v.error("%s has %d too few arguments for condition \"%s\"\n", v.where(key, value), -d, condition)
	}
}

func (v *validator) handleForApplication(key, value string) {
	v.typeKeys["Application"] = append(v.typeKeys["Application"], key)
}

func (v *validator) handleForLink(key, value string) {
	v.typeKeys["Link"] = append(v.typeKeys["Link"], key)
}

func (v *validator) handleForFSDevice(key, value string) {
	v.typeKeys["FSDevice"] = append(v.typeKeys["FSDevice"], key)
}

func (v *validator) handleForMimeType(key, value string) {
	v.typeKeys["MimeType"] = append(v.typeKeys["MimeType"], key)
}
