// A drop-in replacement for desktop-file-validate that ignores unknown keys.
//
// A port of validate.c, validator.c and mimeutils.c of desktop-file-utils 0.29
// (https://gitlab.freedesktop.org/xdg/desktop-file-utils):
//
//	Copyright (C) 2002, 2004 Red Hat, Inc.
//	Copyright (C) 2007-2009 Vincent Untz <vuntz@gnome.org>
//	Copyright (C) 2008 Novell, Inc.
//
// This program is free software; you can redistribute it and/or modify it under
// the terms of the GNU General Public License as published by the Free Software
// Foundation; either version 2 of the License, or (at your option) any later
// version. It is distributed WITHOUT ANY WARRANTY.
//
// The one intended difference: a key that is not in the Desktop Entry
// Specification (e.g. one of a newer version of it) is accepted silently, even
// without the "X-" prefix. Everything else (messages, exit status, options) is
// as in the original. ../../desktop-file-validate is the same in Python; keep
// the two in step.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const version = "0.29"

const help = `Usage:
  desktop-file-validate [OPTION?]

Validate desktop entry files according to the Desktop Entry specification 1.5.
For information about this specification, see:
	http://freedesktop.org/wiki/Specifications/desktop-entry-spec

Help Options:
  -h, --help              Show help options

Application Options:
  --no-hints              Do not output hints to improve desktop file
  --no-warn-deprecated    Do not warn about usage of deprecated items
  --warn-kde              Warn if KDE extensions to the specification are used
  --version               Show the program version
`

type options struct {
	warnKDE, noDeprecated, noHints, colors bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var opt options
	var showVersion bool
	var files []string
	for i, arg := range args {
		if arg == "--" {
			files = append(files, args[i+1:]...)
			break
		}
		switch {
		case arg == "-h" || arg == "--help" || arg == "-?":
			fmt.Fprint(stdout, help)
			return 0
		case arg == "--warn-kde":
			opt.warnKDE = true
		case arg == "--no-warn-deprecated":
			opt.noDeprecated = true
		case arg == "--no-hints":
			opt.noHints = true
		case arg == "--version":
			showVersion = true
		case len(arg) > 1 && arg[0] == '-':
			fmt.Fprintf(stderr, "Error while parsing arguments: Unknown option %s\n", arg)
			return 1
		default:
			files = append(files, arg)
		}
	}
	if showVersion {
		fmt.Fprintln(stdout, "desktop-file-validate "+version)
		return 0
	}
	if len(files) == 0 {
		fmt.Fprintf(stderr, "See \"%s --help\" for correct usage.\n", filepath.Base(os.Args[0]))
		return 1
	}
	if f, ok := stdout.(*os.File); ok {
		info, err := f.Stat()
		opt.colors = err == nil && info.Mode()&os.ModeCharDevice != 0 &&
			os.Getenv("TERM") != "dumb" && os.Getenv("NO_COLOR") == ""
	}

	out := bufio.NewWriter(stdout)
	defer out.Flush()
	status := 0
	for _, file := range files {
		if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
			out.Flush()
			fmt.Fprintf(stderr, "%s: file does not exist\n", file)
			status = 1
		} else if !validateFile(file, opt, out) {
			status = 1
		}
	}
	return status
}

// trimSpace etc. use the whitespace of g_ascii_isspace()
const space = " \t\n\r\f"

func isSpace(c byte) bool { return strings.IndexByte(space, c) >= 0 }
