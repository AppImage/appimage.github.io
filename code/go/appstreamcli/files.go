// Files, directory trees and desktop entries.

package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxFileSize = 16 * 1024 * 1024

func regexpMust(s string) *regexp.Regexp { return regexp.MustCompile(s) }

func joinPath(dir, name string) string {
	if dir == "" || strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + "/" + name
}

func baseName(path string) string {
	trimmed := strings.TrimRight(path, "/")
	if trimmed == "" {
		return "/"
	}
	return trimmed[strings.LastIndexByte(trimmed, '/')+1:]
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func realPath(path string) string {
	if !strings.HasPrefix(path, "/") {
		if wd, err := os.Getwd(); err == nil {
			path = joinPath(wd, path)
		}
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path
	}
	return real
}

func errorText(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		s := errno.Error()
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return err.Error()
}

func openErrorText(path string, err error) string {
	if abs, e := filepath.Abs(path); e == nil {
		path = abs
	}
	return "Error opening file " + path + ": " + errorText(err)
}

// readFile reads a regular file of limited size; with inside set, only if it
// resolves to something in that directory.
func readFile(path, inside string, decompress bool) ([]byte, error) {
	if inside != "" {
		real := realPath(path)
		if real != inside && !strings.HasPrefix(real, strings.TrimRight(inside, "/")+"/") {
			return nil, errors.New("Refusing to read a file outside of the directory")
		}
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, errors.New("Is a directory")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("Not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, err
	}
	if decompress && len(data) <= maxFileSize {
		if unpack := compression(path, data); unpack != nil {
			if data, err = unpack(data); err != nil {
				return nil, err
			}
		}
	}
	if len(data) > maxFileSize {
		return nil, errors.New("File is too large")
	}
	return data, nil
}

type decompressError string

func (e decompressError) Error() string { return string(e) }

// gunzip reads the first gzip member, like GZlibDecompressor.
func gunzip(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}
	failed := func(err error) ([]byte, error) {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, decompressError("Need more input")
		}
		return nil, decompressError("Invalid compressed data")
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return failed(err)
	}
	z.Multistream(false)
	out, err := io.ReadAll(io.LimitReader(z, maxFileSize+1))
	if err != nil && len(out) <= maxFileSize {
		return failed(err)
	}
	return out, nil
}

// zstdFrameLength is the length of the first frame, an error when it is not all there.
func zstdFrameLength(data []byte) (int, error) {
	const prefix = "can not decompress data: "
	short := decompressError(prefix + "Operation made no progress over multiple calls, due to input being empty")
	little := func(b []byte) (v uint64) {
		for i := len(b) - 1; i >= 0; i-- {
			v = v<<8 | uint64(b[i])
		}
		return v
	}
	upTo := func(n int) []byte {
		if n > len(data) {
			n = len(data)
		}
		return data[:n]
	}
	magic := little(upTo(4))
	end := 0
	switch {
	case len(data) >= 4 && magic&0xfffffff0 == 0x184d2a50:
		tail := upTo(8)[4:]
		end = 8 + int(little(tail))
	case len(data) >= 4 && magic != 0xfd2fb528:
		return 0, decompressError(prefix + "Unknown frame descriptor")
	case len(data) < 5:
		return 0, short
	default:
		flags := int(data[4])
		sizeFlag, single := flags>>6, flags>>5&1
		if flags&8 != 0 {
			return 0, decompressError(prefix + "Unsupported frame parameter")
		}
		end = 5 + (1 - single) + []int{0, 1, 2, 4}[flags&3] + []int{single, 2, 4, 8}[sizeFlag]
		for last := false; !last; {
			if end+3 > len(data) {
				return 0, short
			}
			header := int(little(data[end : end+3]))
			last = header&1 != 0
			kind, size := header>>1&3, header>>3
			if kind == 3 {
				return 0, decompressError(prefix + "Data corruption detected")
			}
			if kind == 1 {
				size = 1
			}
			end += 3 + size
		}
		end += 4 * (flags >> 2 & 1)
	}
	if end > len(data) {
		return 0, short
	}
	return end, nil
}

// unzstd reads the first zstd frame, through the zstd program.
func unzstd(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}
	length, err := zstdFrameLength(data)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, "zstd", "-dcq")
	child.Stdin = bytes.NewReader(data[:length])
	pipe, err := child.StdoutPipe()
	if err != nil {
		return nil, decompressError("can not decompress data: " + err.Error())
	}
	if err := child.Start(); err != nil {
		return nil, decompressError("can not decompress data: the zstd program is not installed")
	}
	out, readErr := io.ReadAll(io.LimitReader(pipe, maxFileSize+1))
	if len(out) > maxFileSize {
		cancel()
		child.Wait()
		return out, nil
	}
	if err := child.Wait(); err != nil || readErr != nil {
		return nil, decompressError("can not decompress data: Data corruption detected")
	}
	return out, nil
}

// compression is what GIO takes the file to be: by its name, else by how it starts.
func compression(path string, data []byte) func([]byte) ([]byte, error) {
	name := strings.ToLower(filepath.Base(path))
	switch {
	case strings.HasSuffix(name, ".gz"):
		return gunzip
	case strings.HasSuffix(name, ".zst"):
		return unzstd
	case strings.HasSuffix(name, ".xml"):
		return nil
	case bytes.HasPrefix(data, []byte{0x1f, 0x8b}):
		return gunzip
	case bytes.HasPrefix(data, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		return unzstd
	}
	return nil
}

// findFiles lists the names of the files in the directory that are not hidden,
// in the order GLib lists them in (by inode).
func findFiles(dir, suffix string) []string {
	f, err := os.Open(dir)
	if err != nil {
		return nil
	}
	defer f.Close()
	infos, err := f.Readdir(-1)
	if err != nil {
		return nil
	}
	inode := func(i int) uint64 {
		if st, ok := infos[i].Sys().(*syscall.Stat_t); ok {
			return uint64(st.Ino)
		}
		return 0
	}
	sort.SliceStable(infos, func(i, j int) bool { return inode(i) < inode(j) })
	hidden := map[string]bool{}
	for _, info := range infos {
		if info.Name() == ".hidden" {
			if listed, err := readFile(joinPath(dir, ".hidden"), realPath(dir), false); err == nil {
				for _, n := range strings.Split(string(listed), "\n") {
					hidden[n] = true
				}
			}
		}
	}
	var out []string
	for _, info := range infos {
		n := info.Name()
		if strings.HasSuffix(n, suffix) && !strings.HasPrefix(n, ".") && !hidden[n] {
			out = append(out, n)
		}
	}
	return out
}

// glibOrder is the order GLib iterates a string hash table filled with these
// keys in, which is the order appstreamcli reports the files in.
func glibOrder(keys []string) []string {
	primes := []uint32{1, 2, 3, 7, 13, 31, 61, 127, 251, 509, 1021, 2039, 4093, 8191, 16381, 32749,
		65521, 131071, 262139, 524287, 1048573, 2097143, 4194301, 8388593}
	type entry struct {
		hash uint32
		key  string
	}
	shift := 3
	table := make([]*entry, 8)
	probe := func(h uint32, taken func(int) bool) int {
		index := int((h * 11) % primes[shift])
		for step := 1; taken(index); step++ {
			index = (index + step) & (len(table) - 1)
		}
		return index
	}
	for i, key := range keys {
		count := i + 1
		h := uint32(5381)
		for k := 0; k < len(key); k++ {
			h = h*33 + uint32(int8(key[k]))
		}
		if h < 2 {
			h = 2
		}
		table[probe(h, func(x int) bool { return table[x] != nil })] = &entry{h, key}
		if len(table) <= count+count/16 {
			// GLib's resize_in_place(): move the entries, pushing others out of the way
			oldSize := len(table)
			shift = 0
			for n := int(float64(count) * 1.333); n > 0; n >>= 1 {
				shift++
			}
			if shift < 3 {
				shift = 3
			}
			table = append(table, make([]*entry, (1<<shift)-oldSize)...)
			placed := map[int]bool{}
			for j := 0; j < oldSize; j++ {
				if table[j] == nil || placed[j] {
					continue
				}
				item := table[j]
				table[j] = nil
				for item != nil {
					index := probe(item.hash, func(x int) bool { return placed[x] })
					placed[index] = true
					item, table[index] = table[index], item
				}
			}
		}
	}
	var out []string
	for _, e := range table {
		if e != nil {
			out = append(out, e.key)
		}
	}
	return out
}

// ---------------------------------------------------------------- files and trees

// validateFile returns false when the file as a whole is not acceptable.
func (v *validator) validateFile(path string) bool {
	v.seen, v.perFile, v.files = map[issueKey]bool{}, map[string][]*issue{}, nil
	v.fname = baseName(path)
	if abs, err := filepath.Abs(path); err == nil {
		v.currentDir = filepath.Dir(abs)
	}
	data, err := readFile(path, "", true)
	if err != nil {
		var broken decompressError
		if errors.As(err, &broken) {
			v.add(nil, "file-read-failed", broken.Error())
		} else {
			v.add(nil, "file-read-failed", openErrorText(path, err))
		}
		return false
	}
	ok := true
	if root := v.parse(data, nil); root != nil {
		switch {
		case root.name == "component":
			v.checkComponent(root, "metainfo")
		case root.name == "components":
			for _, c := range root.elements() {
				if c.name == "component" {
					v.checkComponent(c, "catalog")
				} else if !unknownElement(c.name) {
					v.add(c, "component-catalog-tag-invalid", c.name)
					ok = false
				}
			}
		case strings.HasPrefix(root.name, "application"):
			v.add(root, "metainfo-ancient")
			ok = false
		default:
			v.add(root, "root-tag-unknown", root.name)
			ok = false
		}
	} else {
		ok = false
	}
	v.fname = ""
	return ok && !v.hasErrors()
}

func (v *validator) hasErrors() bool {
	for _, issues := range v.perFile {
		for _, i := range issues {
			if i.severity == 'E' || i.severity == 'W' {
				return true
			}
		}
	}
	return false
}

func (v *validator) validateTree(rootDir string) {
	// like os.path.join(): without cleaning the path
	join := func(parts ...string) string {
		p := rootDir
		for _, x := range parts {
			p = joinPath(p, x)
		}
		return p
	}
	metainfo, apps := join("usr", "share", "metainfo"), join("usr", "share", "applications")
	if !isDir(metainfo) {
		metainfo = join("share", "metainfo")
		if !isDir(metainfo) {
			v.add(nil, "dir-no-metadata-found")
			return
		}
		apps = join("share", "applications")
	}
	if !isDir(apps) {
		v.add(nil, "dir-applications-not-found")
	}
	realRoot := realPath(rootDir)
	components := map[string]*component{}
	var names []string
	for _, name := range findFiles(metainfo, ".xml") {
		path := joinPath(metainfo, name)
		if !exists(path) {
			continue
		}
		v.fname = name
		data, err := readFile(path, realRoot, false)
		if err != nil {
			v.add(nil, "file-read-failed", openErrorText(path, err))
			continue
		}
		if root := v.parse(data, nil); root != nil {
			switch {
			case root.name == "component":
				components[name] = v.checkComponent(root, "metainfo")
				names = append(names, name)
			case root.name == "components":
				v.add(root, "metainfo-multiple-components")
			case strings.HasPrefix(root.name, "application"):
				v.add(root, "metainfo-ancient")
			}
		}
		v.fname = ""
	}
	v.fname = ""
	desktopFiles := map[string]bool{}
	for _, n := range findFiles(apps, ".desktop") {
		desktopFiles[n] = true
	}
	for _, name := range glibOrder(names) {
		v.checkRelationToDesktop(name, components[name], apps, desktopFiles, realRoot)
	}
}

func (v *validator) checkRelationToDesktop(fname string, cpt *component, apps string,
	desktopFiles map[string]bool, realRoot string) {
	if cpt.id == nil {
		return
	}
	v.cpt, v.fname = cpt, fname
	id := *cpt.id
	base := strings.TrimSuffix(id, ".desktop")
	if fname != base+".metainfo.xml" && fname != base+".appdata.xml" &&
		fname != id+".metainfo.xml" && fname != id+".appdata.xml" {
		v.add(nil, "metainfo-filename-cid-mismatch")
	}
	entries := cpt.launchables["desktop-id"]
	if cpt.kind == "desktop-application" && len(entries) > 0 {
		desktopID := entries[0]
		if desktopFiles[desktopID] {
			v.checkDesktopFile(cpt, joinPath(apps, desktopID), desktopID, realRoot)
		} else {
			v.add(nil, "desktop-file-not-found")
		}
	}
	v.cpt, v.fname = nil, ""
}

type desktopIssue struct {
	tag  string
	hint *string
}

func (v *validator) checkDesktopFile(cpt *component, path, desktopID, realRoot string) {
	data, err := readFile(path, realRoot, false)
	if err != nil {
		v.add(nil, "desktop-file-load-failed", openErrorText(path, err))
		return
	}
	issues, err := parseDesktopEntry(cpt, desktopID, data)
	if err != nil {
		v.add(nil, "desktop-file-load-failed", err.Error())
		return
	}
	for _, i := range issues {
		key := issueKey{file: desktopID, tag: i.tag, hint: orNull(i.hint), line: -2}
		if !v.seen[key] {
			v.seen[key] = true
			v.record(desktopID, &issue{tag: i.tag, severity: 'U', hint: i.hint, line: -1})
		}
	}
	if len(cpt.categories) == 0 {
		v.add(nil, "app-categories-missing")
	}
}

// ---------------------------------------------------------------- desktop entries

type keyGroup struct {
	keys   []string
	values map[string]string
}

// printable replaces every byte that is not part of UTF-8.
func printable(s string) string {
	var b strings.Builder
	for _, r := range s { // yields one U+FFFD for each such byte
		b.WriteRune(r)
	}
	return b.String()
}

var keyNameRe = regexp.MustCompile(`^([^=\[\]]+)(?:\[([^\]]*)\])?$`)

func isKeyName(key string) bool {
	m := keyNameRe.FindStringSubmatch(key)
	if m == nil || strings.HasPrefix(m[1], " ") || strings.HasSuffix(m[1], " ") {
		return false
	}
	for _, c := range m[2] {
		if !(unicode.IsLetter(c) && utf8.ValidRune(c) && c != utf8.RuneError || unicode.IsNumber(c) ||
			strings.ContainsRune("-_.@", c)) {
			return false
		}
	}
	return true
}

const keySpace = " \t\n\r\f"

// parseKeyFile is like g_key_file_load_from_data().
func parseKeyFile(data []byte) (map[string]*keyGroup, error) {
	groups := map[string]*keyGroup{}
	var group *keyGroup
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if i := strings.IndexByte(line, 0); i >= 0 {
			line = line[:i]
		}
		written := line
		line = strings.TrimLeft(line, keySpace)
		if line == "" || line[0] == '#' {
			continue
		}
		end := strings.IndexByte(line, ']')
		if line[0] == '[' && end >= 0 && strings.Trim(line[end+1:], " \t") == "" {
			name := line[1:end]
			bad := name == ""
			for i := 0; i < len(name); i++ {
				bad = bad || name[i] == '[' || name[i] == ']' || name[i] < ' ' || name[i] == 0x7f
			}
			if bad {
				return nil, fmt.Errorf("Invalid group name: %s", printable(name))
			}
			group = groups[name]
			if group == nil {
				group = &keyGroup{values: map[string]string{}}
				groups[name] = group
			}
			continue
		}
		equals := strings.IndexByte(line, '=')
		if equals <= 0 {
			return nil, fmt.Errorf("Key file contains line \u201c%s\u201d which is not a key-value pair, group, or comment",
				printable(written))
		}
		if group == nil {
			return nil, errors.New("Key file does not start with a group")
		}
		key := strings.TrimRight(line[:equals], keySpace)
		if !isKeyName(key) {
			return nil, fmt.Errorf("Invalid key name: %s", printable(key))
		}
		if _, ok := group.values[key]; !ok {
			group.keys = append(group.keys, key)
		}
		group.values[key] = strings.TrimLeft(line[equals+1:], keySpace)
	}
	return groups, nil
}

var escapeRe = regexp.MustCompile(`(?s)\\(.?)`)

// str is like g_key_file_get_string(): the value, whether there is one, and an
// error message.
func (g *keyGroup) str(key string) (string, bool, string) {
	value, ok := g.values[key]
	if !ok {
		return "", false, "missing"
	}
	if !utf8.ValidString(value) {
		return "", false, fmt.Sprintf("Key file contains key \u201c%s\u201d with value \u201c%s\u201d which is not UTF-8",
			printable(key), printable(value))
	}
	bad := false
	value = escapeRe.ReplaceAllStringFunc(value, func(m string) string {
		switch m[1:] {
		case "s":
			return " "
		case "n":
			return "\n"
		case "t":
			return "\t"
		case "r":
			return "\r"
		case `\`:
			return `\`
		}
		bad = true
		return m
	})
	if bad {
		return "", false, fmt.Sprintf("Key file contains key \u201c%s\u201d which has a value that cannot be interpreted.",
			printable(key))
	}
	return value, true, ""
}

var posixLocaleRe = regexp.MustCompile(`^(?:C|POSIX|[A-Za-z]{2,3}(?:_[A-Za-z]{4})?(?:_(?:[A-Za-z]{2}|[0-9]{3}))?)` +
	`(?:\.[A-Za-z0-9\-]+)?(?:@[A-Za-z0-9]+)?$`)

// cEscape is g_strescape()
func cEscape(s string) string {
	var b strings.Builder
	short := map[byte]string{8: `\b`, 12: `\f`, 10: `\n`, 13: `\r`, 9: `\t`, 11: `\v`, 92: `\\`, 34: `\"`}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if e, ok := short[c]; ok {
			b.WriteString(e)
		} else if c < 32 || c >= 127 {
			fmt.Fprintf(&b, "\\%03o", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// parseDesktopEntry is as_desktop_entry_parse_file(), as far as it matters to
// the validator.
func parseDesktopEntry(cpt *component, basename string, data []byte) (issues []desktopIssue, err error) {
	id := basename
	cpt.id = &id
	groups, err := parseKeyFile(data)
	if err != nil {
		return nil, err
	}
	group := groups["Desktop Entry"]
	if group == nil {
		return nil, fmt.Errorf("Data in '%s' does not contain a valid Desktop Entry.", basename)
	}
	add := func(tag string, hint ...string) {
		i := desktopIssue{tag: tag}
		if len(hint) > 0 {
			i.hint = &hint[0]
		}
		issues = append(issues, i)
	}
	flag := func(key string) string {
		v, _, _ := group.str(key)
		return strings.ToLower(v)
	}
	if flag("Type") != "application" || flag("X-AppStream-Ignore") == "true" {
		return issues, nil
	}
	if flag("Hidden") == "true" {
		add("desktop-entry-hidden-set")
	}
	if v, ok, _ := group.str("OnlyShowIn"); ok && v == "" {
		add("desktop-entry-empty-onlyshowin")
	}

	if parts := strings.SplitN(basename, ".", 3); len(parts) == 3 {
		if dataTLD[parts[0]] && strings.HasSuffix(basename, ".desktop") {
			id = basename[:len(basename)-8]
		}
	} else {
		id = strings.ToLower(basename)
	}

	hadName := cpt.name != ""
	hadSummary := cpt.name != "" // sic
	hadCategories := len(cpt.categories) > 0

	for _, key := range group.keys {
		if key == "Type" {
			continue
		}
		if start := strings.IndexByte(key, '['); start >= 0 && strings.Contains(key[start:], "]") {
			locale := key[start+1 : start+strings.IndexByte(key[start:], ']')]
			if strings.HasSuffix(locale, ".utf-8") || strings.HasSuffix(locale, ".UTF-8") {
				locale = locale[:len(locale)-6]
			}
			if locale == "x-test" || locale == "xx" {
				continue
			}
			if len(locale) >= 64 || !posixLocaleRe.MatchString(locale) {
				add("desktop-entry-locale-invalid", cEscape(key))
				continue
			}
		}
		value, ok, message := group.str(key)
		if message != "" {
			add("desktop-entry-bad-data", message)
		}
		if !ok {
			continue
		}
		clean := strings.Map(func(c rune) rune {
			if c < ' ' || c >= 0x7f && c <= 0x9f {
				return utf8.RuneError
			}
			return c
		}, value)
		if clean != value {
			add("desktop-entry-value-invalid-chars", key)
			value = clean
		}
		quoted := strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) ||
			strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")
		if strings.HasPrefix(key, "Name") || strings.HasPrefix(key, "Comment") {
			had := hadSummary
			if strings.HasPrefix(key, "Name") {
				had = hadName
			}
			if !had && quoted {
				add("desktop-entry-value-quoted", key+": "+value)
			}
		} else if key == "Categories" && !hadCategories {
			for _, c := range strings.Split(value, ";") {
				if c == "" || categoryIsBad(c) {
					continue
				}
				if isCategory(c) {
					cpt.categories = append(cpt.categories, c)
				} else {
					add("desktop-entry-category-invalid", c)
				}
			}
		}
	}
	return issues, nil
}
