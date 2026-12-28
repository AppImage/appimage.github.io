// appstreamcli: validator compatible with "appstreamcli validate-tree" (and
// "validate") that ignores what it does not know.
//
// Reference: AppStream 1.2.4 (tag v1.2.4, commit
// 55a69c4f833a7cbc7513c0f0555303de2e5e31b2, https://github.com/ximion/appstream).
// The checks, issue tags, severities, explanations and data lists are ported
// from src/as-validator.c, src/as-validator-issue-tag.h,
// src/as-desktop-entry.c, tools/ascli-actions-validate.c and data/ of that
// version.
// Copyright (C) 2014-2026 Matthias Klumpp and the AppStream authors (original)
// SPDX-License-Identifier: LGPL-2.1-or-later
//
// The one intended difference: element names, attributes and property values
// that AppStream 1.2.4 has never heard of (a newer specification may add them)
// produce no issue. Set APPSTREAMCLI_REPORT_UNKNOWN=1 to report them like the
// original (for comparing with it).
//
// Other differences: it never uses the network (as with --no-net); XML is read
// by a small parser of its own, which fetches nothing and limits entity
// expansion, so the text of xml-markup-invalid hints differs from libxml2's;
// validate-tree does not read files that resolve to outside DIRECTORY.
//
// The Python version in code/appstreamcli behaves the same; change both.
//
// Build: go build -o ../../bin/appstreamcli .
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

const asVersion = "1.2.4"

var stdout = bufio.NewWriter(os.Stdout)

func out(s string) { stdout.WriteString(s) }

func errLine(s string) {
	stdout.Flush()
	os.Stderr.WriteString(s + "\n")
}

var severityNames = map[byte]string{'E': "error", 'W': "warning", 'I': "info", 'P': "pedantic"}

// splitWords is as_markup_strsplit_words()
func splitWords(text string, width int) []string {
	if text == "" {
		return nil
	}
	var lines []string
	var line strings.Builder
	count := 0
	dropLast := func(s string) string {
		_, size := utf8.DecodeLastRuneInString(s)
		return s[:len(s)-size]
	}
	for _, token := range strings.Split(text, " ") {
		length := runeLen(token)
		newline := strings.Contains(token, "\n")
		if count+length < width {
			if newline {
				word := token
				if word != "" {
					word += " "
				} else {
					word = " "
				}
				lines = append(lines, line.String()+word)
				line.Reset()
				count = 0
			} else {
				line.WriteString(token + " ")
				count += length + 1
			}
			continue
		}
		lines = append(lines, dropLast(line.String())+"\n")
		line.Reset()
		count = 0
		if newline {
			lines = append(lines, token)
		} else {
			line.WriteString(token + " ")
			count = length + 1
		}
	}
	if line.Len() > 0 {
		lines = append(lines, dropLast(line.String())+"\n")
	}
	if len(lines) > 0 && !strings.HasPrefix(text, "\n") && lines[0] == "\n" {
		lines = lines[1:]
	}
	return lines
}

// wrap is ascli_format_long_output()
func wrap(text string, width, indent int) string {
	if indent >= width {
		indent = width - 4
	}
	result := strings.Join(splitWords(text, width-indent), "")
	if result != "" {
		_, size := utf8.DecodeLastRuneInString(result)
		result = result[:len(result)-size]
	}
	if indent > 0 {
		pad := strings.Repeat(" ", indent)
		result = pad + strings.ReplaceAll(result, "\n", "\n"+pad)
	}
	return result
}

var colors = map[byte]int{'E': 31, 'W': 33, 'I': 32, 'P': 37, 'U': 35}

func formatIssue(i *issue, indent int, color bool) string {
	cid, line := "~", "~"
	if i.cid != nil {
		cid = *i.cid
	}
	if i.line >= 0 {
		line = fmt.Sprint(i.line)
	}
	text := fmt.Sprintf("%s%c: %s:%s: ", strings.Repeat(" ", indent), i.severity, cid, line)
	if color {
		text += fmt.Sprintf("\x1b[%dm%s\x1b[0m", colors[i.severity], i.tag)
	} else {
		text += i.tag
	}
	if i.hint != nil {
		if len(text)+len(*i.hint) > 100 {
			text += "\n" + wrap(*i.hint, 100-(indent+5), indent+5)
		} else {
			text += " " + *i.hint
		}
	}
	return text
}

type options struct {
	pedantic, explain, strict, color bool
	format, override                 *string
}

type counters map[byte]int

func printResult(v *validator, o *options, alwaysNames bool, counts counters) bool {
	passed := true
	names := len(v.files) > 1 || alwaysNames
	indent := 0
	if names {
		indent = 2
	}
	for _, fname := range glibOrder(v.files) {
		if names {
			if o.color {
				out("\x1b[1m" + fname + "\x1b[0m\n")
			} else {
				out(fname + "\n")
			}
		}
		for _, i := range v.perFile[fname] {
			counts[i.severity]++
			if i.severity == 'E' || i.severity == 'W' || o.strict && i.severity != 'P' {
				passed = false
			}
			if i.severity == 'P' && !o.pedantic {
				continue
			}
			title := formatIssue(i, indent, o.color)
			if o.explain {
				explanation := "(null)"
				if i.explanation != nil {
					explanation = wrap(*i.explanation, 100, indent+3)
				}
				out(title + "\n" + explanation + "\n\n")
			} else {
				out(title + "\n")
			}
		}
		if !o.explain {
			out("\n")
		}
	}
	return passed
}

func printSummary(passed bool, counts counters, color bool) {
	var stats []string
	for i, label := range []string{"errors", "warnings", "infos", "pedantic"} {
		if n := counts["EWIP"[i]]; n != 0 {
			stats = append(stats, fmt.Sprintf("%s: %d", label, n))
		}
	}
	mark, code := "\u2718", 31
	if passed {
		mark, code = "\u2714", 32
	}
	if color {
		mark = fmt.Sprintf("\x1b[%dm%s\x1b[0m", code, mark)
	}
	switch {
	case !passed:
		out(mark + " Validation failed: " + strings.Join(stats, ", ") + "\n")
	case len(stats) > 0:
		out(mark + " Validation was successful: " + strings.Join(stats, ", ") + "\n")
	default:
		out(mark + " Validation was successful.\n")
	}
}

func yamlScalar(value string) string {
	control := false
	for i := 0; i < len(value); i++ {
		control = control || value[i] < ' ' || value[i] == 0x7f
	}
	if !control {
		return "'" + strings.ReplaceAll(value, "'", "''") + "'"
	}
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(value); i++ {
		switch c := value[i]; c {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if c < ' ' || c == 0x7f {
				fmt.Fprintf(&b, "\\x%02x", c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func printYAML(v *validator) {
	for _, fname := range glibOrder(v.files) {
		passed := "yes"
		var entries []string
		for _, i := range v.perFile[fname] {
			var fields []string
			field := func(k, value string) { fields = append(fields, "      '"+k+"': "+value) }
			field("tag", yamlScalar(i.tag))
			if i.severity != 'U' {
				field("severity", yamlScalar(severityNames[i.severity]))
			}
			if i.cid != nil {
				field("component", yamlScalar(*i.cid))
			}
			if i.line > 0 {
				field("line", fmt.Sprint(i.line))
			}
			if i.hint != nil {
				field("hint", yamlScalar(*i.hint))
			}
			if i.explanation != nil {
				field("explanation", yamlScalar(*i.explanation))
			}
			if i.severity == 'E' || i.severity == 'W' {
				passed = "no"
			}
			entries = append(entries, "    {\n"+strings.Join(fields, ",\n")+"\n    }")
		}
		out("---\n{\n  'File': " + yamlScalar(fname) + ",\n  'Validator': '" + asVersion + "',\n  'Issues': [\n" +
			strings.Join(entries, ",\n") + "],\n  'Passed': '" + passed + "'\n}\n")
	}
}

const optionHelp = `  --pedantic       Also show pedantic hints.
  --explain        Print detailed explanation for found issues.
  --no-net         Do not use network access.
  --strict         Fail validation if any issue is emitted that is not of pedantic severity.
  --format         Format of the generated report (valid values are 'text' and 'yaml').
  --override       Override the severities of selected issue tags.
`

var commands = []struct{ name, operand, summary string }{
	{"validate", "FILE", "Validate AppStream XML files for issues."},
	{"validate-tree", "DIRECTORY", "Validate an installed file-tree of an application for valid metadata."},
}

func usageError(message, command string) int {
	if command != "validate" && command != "validate-tree" {
		words := strings.Fields(message)
		errLine("Command '" + words[len(words)-1] + "' is unknown. Run 'appstreamcli --help' for a list of available commands.")
		return 1
	}
	out(message + "\n")
	errLine("Run 'appstreamcli --help' to see a list of available commands and options, and " +
		"'appstreamcli " + command + " --help' to see a list of options specific for this subcommand.")
	return 1
}

func applyOverrides(v *validator, overrides *string) bool {
	if overrides == nil || *overrides == "" {
		return true
	}
	severities := map[string]byte{"error": 'E', "warning": 'W', "info": 'I', "pedantic": 'P'}
	isSerious := func(s byte) bool { return s == 'E' || s == 'W' }
	for _, item := range strings.Split(*overrides, ",") {
		equals := strings.IndexByte(item, '=')
		if equals < 0 {
			errLine("The format of validator issue override '" + item + "' is invalid (should be 'tag=severity')")
			return false
		}
		tag := item[:equals]
		severity, valid := severities[item[equals+1:]]
		info, known := tagData[tag]
		current := info.sev
		if s, ok := v.overrides[tag]; ok {
			current = s
		}
		var message string
		switch {
		case !valid:
			message = "The new issue severity for tag '" + tag + "' is invalid."
		case !known:
			message = "The issue tag '" + tag + "' is not recognized."
		case isSerious(current) && !isSerious(severity) && !demotionAllowlist[tag]:
			message = "It is not allowed to downgrade the severity of tag '" + tag +
				"' to one that allows validation to pass."
		default:
			v.overrides[tag] = severity
			continue
		}
		errLine("Can not override issue tag: " + message)
		return false
	}
	return true
}

func run(argv []string) int {
	o := &options{color: true}
	var args []string
	showHelp, showVersion := false, false
	command := "COMMAND"
	for _, a := range argv {
		if !strings.HasPrefix(a, "-") {
			command = a
			break
		}
	}
	for i := 0; i < len(argv); {
		arg := argv[i]
		i++
		name, value, hasValue := arg, "", false
		if k := strings.IndexByte(arg, '='); k >= 0 {
			name, value, hasValue = arg[:k], arg[k+1:], true
		}
		if arg == "--" {
			args = append(args, argv[i:]...)
			break
		}
		switch {
		case arg == "--pedantic":
			o.pedantic = true
		case arg == "--explain":
			o.explain = true
		case arg == "--strict":
			o.strict = true
		case arg == "--no-net" || arg == "--verbose" || arg == "--profile":
		case arg == "--no-color":
			o.color = false
		case arg == "--version":
			showVersion = true
		case arg == "-h" || arg == "--help":
			showHelp = true
		case name == "--format" || name == "--override":
			if !hasValue {
				if i >= len(argv) {
					return usageError("Missing argument for "+name, command)
				}
				value = argv[i]
				i++
			}
			if name == "--format" {
				o.format = &value
			} else {
				o.override = &value
			}
		case strings.HasPrefix(arg, "-") && arg != "-":
			return usageError("Unknown option "+arg, command)
		default:
			args = append(args, arg)
		}
	}
	if showVersion {
		out("AppStream version: " + asVersion + "\n")
		return 0
	}
	command = ""
	given := len(args) > 0
	if given {
		command, args = args[0], args[1:]
	}
	var operand, summary string
	for _, c := range commands {
		if c.name == command {
			operand, summary = c.operand, c.summary
		}
	}
	if operand == "" {
		if given {
			errLine("Command '" + command + "' is unknown. Run 'appstreamcli --help' for a list of available commands.")
			return 1
		}
		if !showHelp {
			errLine("You need to specify a command.\nRun 'appstreamcli --help' to see a full list of " +
				"available command line options.")
			return 1
		}
		out("Usage:\n  appstreamcli [OPTION\u2026] COMMAND\n\nCommands:\n")
		for _, c := range commands {
			out("  " + c.name + " " + c.operand + " - " + c.summary + "\n")
		}
		return 0
	}
	if showHelp {
		out("Usage:\n  appstreamcli [OPTION\u2026] " + command + " " + operand +
			"\n\nAppStream command-line interface\n '" + command + "' command\n " + summary +
			"\n\nHelp Options:\n  -h, --help       Show help options\n\nApplication Options:\n" + optionHelp + "\n")
		return 0
	}

	if info, err := os.Stdout.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		o.color = false
	}
	v := newValidator()
	yaml := false
	if o.format != nil {
		switch *o.format {
		case "yaml":
			yaml = true
		case "text":
			o.pedantic, o.explain, o.color = true, true, false
		default:
			out("The validator can not create reports in the '" + *o.format +
				"' format. You may select 'yaml' or 'text' instead.\n")
			return 1
		}
	}
	counts := counters{}

	if command == "validate-tree" {
		if len(args) == 0 {
			out("You need to specify a root directory to start validation!\n")
			return 1
		}
		if !applyOverrides(v, o.override) {
			return 1
		}
		v.validateTree(args[0])
		if yaml {
			printYAML(v)
			if v.hasErrors() {
				return 3
			}
			return 0
		}
		passed := printResult(v, o, true, counts)
		printSummary(passed, counts, o.color)
		if passed {
			return 0
		}
		return 3
	}

	if len(args) == 0 {
		errLine("You need to specify at least one file to validate!")
		return 1
	}
	if !applyOverrides(v, o.override) {
		return 1
	}
	var files []string
	for _, path := range args {
		if strings.Contains(path, ".releases.xml") && !yaml {
			name := baseName(path)
			if !strings.HasSuffix(name, ".releases.xml") && !strings.HasSuffix(name, ".releases.xml.in") {
				errLine("Unable to add release metadata file: The release metadata file '" + name + "' is named incorrectly.")
				return 5
			}
			data, err := readFile(path, "", false)
			if err != nil {
				errLine("Unable to add release metadata file: " + openErrorText(path, err))
				return 5
			}
			v.releaseData = append(v.releaseData, releaseData{name, data})
		} else {
			files = append(files, path)
		}
	}
	if len(files) == 0 {
		errLine("You need to specify at least one MetaInfo file to validate.\nRelease metadata files " +
			"can currently not be validated without their accompanying MetaInfo file.")
		return 1
	}
	passed := true
	for _, path := range files {
		if !exists(path) {
			if yaml {
				out("File '" + path + "' does not exist.\n")
				return 3
			}
			errLine("File '" + path + "' does not exist.")
			passed = false
			continue
		}
		if !v.validateFile(path) {
			passed = false
		}
		if !yaml && !printResult(v, o, len(files) >= 2, counts) {
			passed = false
		}
	}
	if yaml {
		printYAML(v)
	} else {
		printSummary(passed, counts, o.color)
	}
	if passed {
		return 0
	}
	return 3
}

func main() {
	env := os.Getenv("APPSTREAMCLI_REPORT_UNKNOWN")
	reportUnknown = env != "" && env != "0"
	code := run(os.Args[1:])
	stdout.Flush()
	os.Exit(code)
}
