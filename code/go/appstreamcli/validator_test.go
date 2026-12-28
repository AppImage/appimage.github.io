package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path string, data []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func validate(t *testing.T, name, data string, n *network) []*issue {
	t.Helper()
	v := newValidator()
	v.network = n
	v.validateFile(write(t, filepath.Join(t.TempDir(), name), []byte(data)))
	var out []*issue
	for _, f := range v.files {
		out = append(out, v.perFile[f]...)
	}
	return out
}

func componentXML(attributes, id, body string) string {
	return "<component " + attributes + "><id>" + id + "</id>" + body + "</component>"
}

func check(t *testing.T, body string, n *network) []*issue {
	t.Helper()
	return validate(t, "org.example.a.metainfo.xml",
		componentXML(`type="desktop-application"`, "org.example.a", body), n)
}

// found lists "severity hint" of the issues with that tag.
func found(issues []*issue, tag string) []string {
	var out []string
	for _, i := range issues {
		if i.tag == tag {
			hint := ""
			if i.hint != nil {
				hint = *i.hint
			}
			out = append(out, string(rune(i.severity))+" "+hint)
		}
	}
	return out
}

func equal(t *testing.T, got, want interface{}) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func has(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("%q does not contain %q", got, want)
	}
}

type server struct {
	url      string
	port     string
	requests []string
}

func newServer(t *testing.T) *server {
	s := &server{}
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests = append(s.requests, r.URL.Path)
		redirect := map[string]string{"/moved": "/ok", "/loop": "/loop", "/to-file": "file:///etc/passwd",
			"/to-ftp": "ftp://example.org/x", "/to-private": "http://10.0.0.1/x"}
		body := map[string]string{"/ok": "xxxxxxxxxx", "/big": strings.Repeat("x", 100000), "/empty": "",
			"/releases.xml": `<releases><release version="1.0" date="2024-01-01"/></releases>`}
		if to, ok := redirect[r.URL.Path]; ok {
			w.Header().Set("Location", to)
			w.WriteHeader(302)
		} else if text, ok := body[r.URL.Path]; ok {
			w.Header().Set("Content-Length", strconv.Itoa(len(text)))
			io.WriteString(w, text)
		} else if r.URL.Path == "/500" {
			w.WriteHeader(500)
		} else {
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(h.Close)
	s.url = h.URL
	_, s.port, _ = net.SplitHostPort(strings.TrimPrefix(h.URL, "http://"))
	return s
}

func allowLoopback(t *testing.T) { t.Setenv(netTestAllow, "127.0.0.1") }

func TestPrivateAddressesAreRefused(t *testing.T) {
	t.Setenv(netTestAllow, "")
	for _, a := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254",
		"100.64.0.1", "0.0.0.0", "224.0.0.1", "::1", "::", "fe80::1", "fc00::1", "::ffff:127.0.0.1",
		"64:ff9b::7f00:1", "2002:7f00:1::1", "2001:db8::1"} {
		if addressAllowed(a) {
			t.Error("allowed", a)
		}
	}
	for _, a := range []string{"8.8.8.8", "140.82.121.3", "2606:4700::1111"} {
		if !addressAllowed(a) {
			t.Error("refused", a)
		}
	}
	s := newServer(t)
	for _, host := range []string{"127.0.0.1", "localhost", "2130706433", "0x7f.1", "[::ffff:127.0.0.1]"} {
		has(t, newNetwork().checkExists("http://"+host+":"+s.port+"/ok"), "non-public address")
	}
	equal(t, len(s.requests), 0)
}

func TestOnlyHTTP(t *testing.T) {
	for _, url := range []string{"file:///etc/passwd", "ftp://example.org/x", "gopher://x/y", "data:,x"} {
		has(t, newNetwork().checkExists(url), "not supported")
	}
}

func TestStatusesAndRedirects(t *testing.T) {
	allowLoopback(t)
	s := newServer(t)
	exists := func(path string) string { return newNetwork().checkExists(s.url + path) }
	equal(t, exists("/ok"), "")
	equal(t, exists("/big"), "")
	equal(t, exists("/moved"), "")
	equal(t, exists("/nope"), "URL was not found on the server.")
	equal(t, exists("/empty"), "Retrieved file size was zero.")
	has(t, exists("/loop"), "redirects followed")
	has(t, exists("/to-file"), `Protocol "file" not supported`)
	has(t, exists("/to-ftp"), `Protocol "ftp" not supported`)
	// the address of every hop is checked
	has(t, exists("/to-private"), "non-public address 10.0.0.1")
	s.requests = nil
	equal(t, exists("/500"), "Unexpected status code: 500")
	equal(t, s.requests, []string{"/500", "/500", "/500", "/500"}) // three retries
}

func TestLimits(t *testing.T) {
	allowLoopback(t)
	s := newServer(t)
	n := newNetwork()
	n.requests = netMaxRequests
	has(t, n.checkExists(s.url+"/ok"), "network limit")
	defer func(old int) { netMaxDownload = old }(netMaxDownload)
	netMaxDownload = 1000
	has(t, newNetwork().download(s.url+"/big").message, "Maximum file size")
}

func TestTimeout(t *testing.T) {
	allowLoopback(t)
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	defer func(old time.Duration) { netRequestSeconds = old }(netRequestSeconds)
	netRequestSeconds = 200 * time.Millisecond
	has(t, newNetwork().checkExists("http://"+silent.Addr().String()+"/"), "timed out")
}

func TestNetworkIssues(t *testing.T) {
	allowLoopback(t)
	s := newServer(t)
	issues := check(t, `<url type="homepage">`+s.url+`/nope</url><releases type="external" url="`+
		s.url+`/releases.xml"/>`, newNetwork())
	equal(t, found(issues, "url-not-reachable"), []string{"W " + s.url + "/nope - URL was not found on the server."})
	equal(t, len(found(issues, "releases-download-failed")), 0)
	issues = check(t, `<releases type="external" url="`+s.url+`/nope"/>`, newNetwork())
	equal(t, found(issues, "releases-download-failed"), []string{"E URL was not found on the server."})
}

// runTool runs the command line; it returns the exit status, stdout and stderr.
func runTool(args ...string) (int, string, string) {
	var out bytes.Buffer
	oldOut, oldErr := stdout, os.Stderr
	r, w, _ := os.Pipe()
	stdout, os.Stderr = bufio.NewWriter(&out), w
	text := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		text <- string(b)
	}()
	code := run(args)
	stdout.Flush()
	w.Close()
	stdout, os.Stderr = oldOut, oldErr
	return code, out.String(), <-text
}

func TestNoNet(t *testing.T) {
	allowLoopback(t)
	s := newServer(t)
	path := write(t, filepath.Join(t.TempDir(), "a.metainfo.xml"),
		[]byte(componentXML("", "a.b.c", `<url type="homepage">`+s.url+`/nope</url>`)))
	_, out, _ := runTool("validate", "--no-net", path)
	t.Setenv("AS_VALIDATE_NONET", "1")
	_, out2, _ := runTool("validate", path)
	if strings.Contains(out+out2, "url-not-reachable") || len(s.requests) != 0 {
		t.Error("used the network", out, out2)
	}
	os.Unsetenv("AS_VALIDATE_NONET")
	_, out, _ = runTool("validate", path)
	has(t, out, "url-not-reachable")
}

func TestOptionsBeforeTheCommand(t *testing.T) {
	dir := t.TempDir()
	for _, option := range []string{"--no-net", "--strict", "--format", "-x"} {
		code, _, errText := runTool(option, "validate-tree", dir)
		equal(t, code, 1)
		has(t, errText, "Command '"+option+"' is unknown.")
	}
	for _, option := range []string{"--no-color", "--verbose", "--profile", "--"} {
		code, _, _ := runTool(option, "validate-tree", dir)
		equal(t, code, 0)
	}
	_, out, _ := runTool("--bogus", "--version")
	equal(t, out, "AppStream version: 1.2.4\n")
	_, _, errText := runTool("--")
	has(t, errText, "You need to specify a command")
	_, out, _ = runTool("validate-tree", "--bogus", dir)
	has(t, out, "Unknown option --bogus")
	_, out, _ = runTool("validate-tree", "--format")
	has(t, out, "Missing argument for --format")
}

func message(data string) string {
	_, m, ok := parseXML([]byte(data))
	if ok {
		return ""
	}
	return m
}

func TestLibxml2Messages(t *testing.T) {
	equal(t, message("<a>\n  <name>x</nam>\n</a>"), "Entity: line 2: parser error : Opening and ending tag "+
		"mismatch: name line 2 and nam\n  <name>x</nam>\n               ^\n")
	has(t, message("<a>A & B</a>"), "xmlParseEntityRef: no name")
	has(t, message("<a>&nbsp;</a>"), "Entity 'nbsp' not defined")
	has(t, message("<a><u t=x></u></a>"), "Couldn't find end of Start Tag u line 1")
	has(t, message("<a>\n"), "Premature end of data in tag a line 1\n\n^\n")
	has(t, message("<a/><b/>"), "Extra content")
	has(t, message("<a><![CDATA[m\ufeff"), "CData section not finished\n\n")
	if n := strings.Count(message("<a>"+strings.Repeat("<", 10000)), "Entity: line"); n > maxXMLErrors {
		t.Error(n, "errors")
	}
}

func TestEncodingsAsAppstreamReadsThem(t *testing.T) {
	body := func(encoding, e string) string {
		return `<?xml version="1.0" encoding="` + encoding + `"?><a>` + e + `</a>`
	}
	equal(t, message(body("UTF-8", "\u00e9")), "")
	has(t, message(body("ISO-8859-1", "\xe9")), "not proper UTF-8")
	has(t, message("\xff\xfe<\x00a\x00/\x00>\x00"), "Start tag expected")
	equal(t, message(body("US-ASCII", "e")), "")
	has(t, message(body("bogus", "e")), "Unsupported encoding bogus")
}

func TestXMLSafety(t *testing.T) {
	secret := write(t, filepath.Join(t.TempDir(), "secret"), []byte("TOPSECRET"))
	root, _, ok := parseXML([]byte(`<!DOCTYPE a [<!ENTITY x SYSTEM "file://` + secret + `">]><a>&x;</a>`))
	if !ok || strings.Contains(root.raw(), "TOPSECRET") {
		t.Error("external entity")
	}
	bomb := `<!DOCTYPE a [<!ENTITY a0 "aaaaaaaaaa">`
	for i := 1; i < 10; i++ {
		bomb += `<!ENTITY a` + strconv.Itoa(i) + ` "` + strings.Repeat("&a"+strconv.Itoa(i-1)+";", 10) + `">`
	}
	has(t, message(bomb+"]><a>&a9;</a>"), "amplification")
	has(t, message(`<!DOCTYPE a [<!ENTITY x "&x;">]><a>&x;</a>`), "loop")
	has(t, message(strings.Repeat("<a>", 100000)), "Excessive depth")
	for _, data := range []string{strings.Repeat("<a ", 100000), "<a>" + strings.Repeat("\xff", 100000)} {
		if message(data) == "" {
			t.Error("accepted")
		}
	}
}

func TestLineOfBlankWithCRLF(t *testing.T) {
	data := "<component>\r\n<id>a.b.c</id>\r\n<description><![CDATA[ ]]>\r\n<p>Text</p>" +
		"\u00e9 \r\n</description>\r\n</component>\r\n"
	var lines []int
	for _, i := range validate(t, "a.metainfo.xml", data, nil) {
		if i.tag == "description-spurious-text" {
			lines = append(lines, i.line)
		}
	}
	equal(t, lines, []int{5})
}

func compressed(t *testing.T, name string, data []byte) map[string]string {
	tags := map[string]string{}
	for _, i := range validate(t, name, string(data), nil) {
		if i.hint != nil {
			tags[i.tag] = *i.hint
		} else {
			tags[i.tag] = "-"
		}
	}
	return tags
}

var smallXML = []byte("<component><id>a.b.c</id></component>")

func TestGzip(t *testing.T) {
	pack := func(data []byte) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Write(data)
		w.Close()
		return b.Bytes()
	}
	packed := pack(smallXML)
	equal(t, compressed(t, "a.xml.gz", packed)["component-name-missing"], "-")
	equal(t, compressed(t, "b.xml.gz", packed[:15])["file-read-failed"], "Need more input")
	equal(t, compressed(t, "c.xml.gz", smallXML)["file-read-failed"], "Invalid compressed data")
	has(t, compressed(t, "d.xml.gz", pack(make([]byte, maxFileSize+10)))["file-read-failed"], "too large")
}

func TestZstd(t *testing.T) {
	if _, err := exec.LookPath("zstd"); err != nil {
		t.Skip("needs zstd")
	}
	pack := func(data []byte) []byte {
		c := exec.Command("zstd", "-q", "-c")
		c.Stdin = bytes.NewReader(data)
		out, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	packed := pack(smallXML)
	equal(t, compressed(t, "a.xml.zst", packed)["component-name-missing"], "-")
	equal(t, compressed(t, "noextension", append(packed, "junk"...))["component-name-missing"], "-")
	has(t, compressed(t, "b.xml.zst", packed[:12])["file-read-failed"], "input being empty")
	has(t, compressed(t, "c.xml.zst", smallXML)["file-read-failed"], "Unknown frame")
	has(t, compressed(t, "d.xml.zst", pack(make([]byte, maxFileSize+10)))["file-read-failed"], "too large")
}

func TestUnknownIsIgnored(t *testing.T) {
	tags := func(issues []*issue) map[string]bool {
		m := map[string]bool{}
		for _, i := range issues {
			m[i.tag] = true
		}
		return m
	}
	equal(t, tags(check(t, `<hologram x="1"/><url type="matrix">https://e.org</url>`, nil)), tags(check(t, "", nil)))
}

func TestHTMLIsReported(t *testing.T) {
	issues := check(t, "<description><div>x</div><p>a<b>b</b><br/><A>c</A></p>"+
		"<ul><li><i>d</i></li><span/></ul></description>", nil)
	equal(t, found(issues, "description-markup-invalid"), []string{"E div"})
	equal(t, found(issues, "description-para-markup-invalid"), []string{"E b", "E br", "E A", "E i"})
	equal(t, found(issues, "description-enum-item-invalid"), []string{"E span"})
}

func TestMisspellings(t *testing.T) {
	issues := check(t, `<updatecontact>a@b.c</updatecontact><url type="homepge">https://e.org</url>`+
		`<releases><release version="1" date="2024-01-01" urgancy="low"/></releases>`+
		`<requires><contorl>pointing</contorl><control>keybaord</control></requires>`, nil)
	equal(t, found(issues, "name-possibly-misspelled"), []string{
		"I updatecontact (did you mean <update_contact>?)",
		"I url/@type 'homepge' (did you mean 'homepage'?)",
		"I release/@urgancy (did you mean @urgency?)",
		"I contorl (did you mean <control>?)",
		"I control 'keybaord' (did you mean 'keyboard'?)"})
	equal(t, misspelling("tag", []string{"tags"}), "")
	equal(t, misspelling("hologram", []string{"homepage"}), "")
}

func TestNotesDoNotFail(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "usr/share/applications"), 0o755)
	metainfo := `<component><id>%s</id><metadata_license>MIT</metadata_license><name>A</name>` +
		`<summary>Fine thing</summary><developer id="org.example"><name>Me</name></developer>` +
		`<url type="homepage">https://e.org</url><description><p>This is a long enough first ` +
		`paragraph, so that nothing is said about its length at all.</p></description>%s</component>`
	for _, c := range [][2]string{{"justaname", ""}, {"my-org.example.app", ""},
		{"org.example.a", "<updatecontact>a</updatecontact>"}} {
		text := strings.Replace(strings.Replace(metainfo, "%s", c[0], 1), "%s", c[1], 1)
		write(t, filepath.Join(dir, "usr/share/metainfo", c[0]+".metainfo.xml"), []byte(text))
	}
	for _, strict := range []bool{false, true} {
		args := []string{"validate-tree", "--no-net", dir}
		if strict {
			args = append(args, "--strict")
		}
		code, out, _ := runTool(args...)
		has(t, out, "name-possibly-misspelled")
		has(t, out, "I: justaname:1: cid-is-not-rdns")
		has(t, out, "I: my-org.example.app:1: cid-rdns-contains-hyphen")
		if !strict { // other infos do fail a strict run
			equal(t, code, 0)
		}
	}
	for _, c := range [][3]string{{"cid-is-not-rdns", "", "E x"},
		{"cid-desktopapp-is-not-rdns", `type="desktop-application"`, "W x"}} {
		severity := func() []string {
			return found(validate(t, "a.metainfo.xml", componentXML(c[1], "x", ""), nil), c[0])
		}
		equal(t, severity(), []string{"I x"})
		reportUnknown = true
		equal(t, severity(), []string{c[2]})
		reportUnknown = false
	}
}

func TestStrictIgnoresAdvisory(t *testing.T) {
	v := newValidator()
	v.record("f", &issue{tag: "cid-is-not-rdns", severity: 'I', line: -1, advisory: true})
	if !printResult(v, &options{strict: true}, false, counters{}) {
		t.Error("an advisory note failed a strict run")
	}
	stdout.Reset(os.Stdout)
}

func TestTreeDoesNotReadOutside(t *testing.T) {
	dir := t.TempDir()
	outside := write(t, filepath.Join(dir, "outside.xml"), []byte("<component/>"))
	metainfo := filepath.Join(dir, "t/usr/share/metainfo")
	os.MkdirAll(metainfo, 0o755)
	if err := os.Symlink(outside, filepath.Join(metainfo, "a.metainfo.xml")); err != nil {
		t.Fatal(err)
	}
	v := newValidator()
	v.validateTree(filepath.Join(dir, "t"))
	var tags []string
	for _, f := range v.files {
		for _, i := range v.perFile[f] {
			tags = append(tags, i.tag)
		}
	}
	has(t, strings.Join(tags, " "), "file-read-failed")
}
