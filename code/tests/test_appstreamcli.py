#!/usr/bin/env python3
"""Tests of code/appstreamcli: python3 -I code/tests/test_appstreamcli.py"""
import gzip
import http.server
import importlib.machinery
import importlib.util
import io
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import unittest

sys.dont_write_bytecode = True
SCRIPT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "appstreamcli")
loader = importlib.machinery.SourceFileLoader("appstreamcli", SCRIPT)
tool = importlib.util.module_from_spec(importlib.util.spec_from_loader(loader.name, loader))
loader.exec_module(tool)

RELEASES = b'<releases><release version="1.0" date="2024-01-01"/></releases>'


class Handler(http.server.BaseHTTPRequestHandler):
    requests = []

    def log_message(self, *args):
        pass

    def do_GET(self):
        Handler.requests.append(self.path)
        code, body, headers = {
            "/ok": (200, b"x" * 10, {}),
            "/big": (200, b"x" * 100000, {}),
            "/empty": (200, b"", {}),
            "/500": (500, b"e", {}),
            "/moved": (302, b"", {"Location": "/ok"}),
            "/loop": (302, b"", {"Location": "/loop"}),
            "/to-file": (302, b"", {"Location": "file:///etc/passwd"}),
            "/to-ftp": (302, b"", {"Location": "ftp://example.org/x"}),
            "/to-private": (302, b"", {"Location": "http://10.0.0.1/x"}),
            "/releases.xml": (200, RELEASES, {}),
        }.get(self.path, (404, b"no", {}))
        self.send_response(code)
        for name, value in headers.items():
            self.send_header(name, value)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


class Server:
    def __enter__(self):
        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        return "http://127.0.0.1:%d" % self.server.server_address[1]

    def __exit__(self, *args):
        self.server.shutdown()
        self.server.server_close()


class Case(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.dir)
        self.environment = dict(os.environ)
        self.addCleanup(self.restore)
        for name in ("APPSTREAMCLI_TEST_ALLOW_ADDRESS", "APPSTREAMCLI_REPORT_UNKNOWN",
                     "AS_VALIDATE_NONET"):
            os.environ.pop(name, None)
        self.report_unknown = tool.REPORT_UNKNOWN
        tool.REPORT_UNKNOWN = False
        Handler.requests = []

    def restore(self):
        os.environ.clear()
        os.environ.update(self.environment)
        tool.REPORT_UNKNOWN = self.report_unknown

    def write(self, name, data):
        path = os.path.join(self.dir, name)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as f:
            f.write(data.encode() if isinstance(data, str) else data)
        return path

    def issues(self, body, data=None, name="org.example.a.metainfo.xml", network=None,
               component='type="desktop-application"', cid="org.example.a"):
        if data is None:
            data = "<component %s><id>%s</id>%s</component>" % (component, cid, body)
        validator = tool.Validator(network)
        validator.validate_file(self.write(name, data))
        return validator.issues()

    def found(self, issues, tag):
        return [(i.severity, i.hint) for i in issues if i.tag == tag]

    def run_tool(self, *args):
        child = subprocess.run([sys.executable, "-I", SCRIPT] + list(args), capture_output=True,
                               timeout=60, cwd=self.dir)
        return child.returncode, child.stdout.decode(), child.stderr.decode()


class NetworkTest(Case):
    def check(self, url):
        return tool.Network().check_exists(url)

    def test_private_addresses_are_refused(self):
        for address in ("127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254",
                        "100.64.0.1", "0.0.0.0", "224.0.0.1", "::1", "::", "fe80::1", "fc00::1",
                        "::ffff:127.0.0.1", "64:ff9b::7f00:1", "2002:7f00:1::1", "2001:db8::1"):
            self.assertFalse(tool.address_allowed(address), address)
        for address in ("8.8.8.8", "140.82.121.3", "2606:4700::1111"):
            self.assertTrue(tool.address_allowed(address), address)
        with Server() as base:
            port = base.rsplit(":", 1)[1]
            for host in ("127.0.0.1", "localhost", "2130706433", "0x7f.1", "[::ffff:127.0.0.1]"):
                self.assertIn("non-public address", self.check("http://%s:%s/ok" % (host, port)))
        self.assertEqual(Handler.requests, [])

    def test_only_http(self):
        for url in ("file:///etc/passwd", "ftp://example.org/x", "gopher://x/y", "data:,x"):
            self.assertIn("not supported", self.check(url))

    def test_statuses_and_redirects(self):
        os.environ["APPSTREAMCLI_TEST_ALLOW_ADDRESS"] = "127.0.0.1"
        with Server() as base:
            self.assertIsNone(self.check(base + "/ok"))
            self.assertIsNone(self.check(base + "/big"))
            self.assertIsNone(self.check(base + "/moved"))
            self.assertEqual(self.check(base + "/nope"), "URL was not found on the server.")
            self.assertEqual(self.check(base + "/empty"), "Retrieved file size was zero.")
            self.assertIn("redirects followed", self.check(base + "/loop"))
            self.assertIn('Protocol "file" not supported', self.check(base + "/to-file"))
            self.assertIn('Protocol "ftp" not supported', self.check(base + "/to-ftp"))
            # the address of every hop is checked
            self.assertIn("non-public address 10.0.0.1", self.check(base + "/to-private"))
            del Handler.requests[:]
            self.assertEqual(self.check(base + "/500"), "Unexpected status code: 500")
            self.assertEqual(Handler.requests, ["/500"] * 4)  # three retries

    def test_limits(self):
        os.environ["APPSTREAMCLI_TEST_ALLOW_ADDRESS"] = "127.0.0.1"
        with Server() as base:
            network = tool.Network()
            network.requests = tool.NET_MAX_REQUESTS
            self.assertIn("network limit", network.check_exists(base + "/ok"))
            old = tool.NET_MAX_DOWNLOAD
            tool.NET_MAX_DOWNLOAD = 1000
            try:
                self.assertIn("Maximum file size", tool.Network().download(base + "/big")[1])
            finally:
                tool.NET_MAX_DOWNLOAD = old

    def test_timeout(self):
        os.environ["APPSTREAMCLI_TEST_ALLOW_ADDRESS"] = "127.0.0.1"
        import socket
        with socket.socket() as silent:
            silent.bind(("127.0.0.1", 0))
            silent.listen(8)
            old = tool.NET_REQUEST_SECONDS
            tool.NET_REQUEST_SECONDS = 0.2
            try:
                self.assertIn("timed out", self.check("http://127.0.0.1:%d/" % silent.getsockname()[1]))
            finally:
                tool.NET_REQUEST_SECONDS = old

    def test_issues(self):
        os.environ["APPSTREAMCLI_TEST_ALLOW_ADDRESS"] = "127.0.0.1"
        with Server() as base:
            body = ('<url type="homepage">%s/nope</url><releases type="external" url="%s/releases.xml"/>'
                    % (base, base))
            issues = self.issues(body, network=tool.Network())
            self.assertEqual(self.found(issues, "url-not-reachable"),
                             [("W", base + "/nope - URL was not found on the server.")])
            self.assertEqual(self.found(issues, "releases-download-failed"), [])
            issues = self.issues('<releases type="external" url="%s/nope"/>' % base,
                                 network=tool.Network())
            self.assertEqual(self.found(issues, "releases-download-failed"),
                             [("E", "URL was not found on the server.")])

    def test_no_net(self):
        os.environ["APPSTREAMCLI_TEST_ALLOW_ADDRESS"] = "127.0.0.1"
        with Server() as base:
            self.write("a.metainfo.xml",
                       '<component><id>a.b.c</id><url type="homepage">%s/nope</url></component>' % base)
            _, out, _ = self.run_tool("validate", "--no-net", "a.metainfo.xml")
            self.assertNotIn("url-not-reachable", out)
            os.environ["AS_VALIDATE_NONET"] = "1"
            _, out, _ = self.run_tool("validate", "a.metainfo.xml")
            self.assertNotIn("url-not-reachable", out)
            self.assertEqual(Handler.requests, [])
            del os.environ["AS_VALIDATE_NONET"]
            _, out, _ = self.run_tool("validate", "a.metainfo.xml")
            self.assertIn("url-not-reachable", out)


class CommandLineTest(Case):
    def test_options_before_the_command(self):
        for option in ("--no-net", "--strict", "--format", "-x"):
            code, _, err = self.run_tool(option, "validate-tree", ".")
            self.assertEqual(code, 1)
            self.assertIn("Command '%s' is unknown." % option, err)
        for option in ("--no-color", "--verbose", "--profile", "--"):
            self.assertEqual(self.run_tool(option, "validate-tree", ".")[0], 0, option)
        self.assertEqual(self.run_tool("--bogus", "--version")[1], "AppStream version: 1.2.4\n")
        self.assertIn("You need to specify a command", self.run_tool("--")[2])
        self.assertIn("Unknown option --bogus", self.run_tool("validate-tree", "--bogus", ".")[1])
        self.assertIn("Missing argument for --format", self.run_tool("validate-tree", "--format")[1])


class XMLTest(Case):
    def message(self, data):
        try:
            tool.parse_xml(data if isinstance(data, bytes) else data.encode())
        except tool.XMLError as e:
            return str(e)
        return None

    def test_libxml2_messages(self):
        self.assertEqual(self.message("<a>\n  <name>x</nam>\n</a>"),
                         "Entity: line 2: parser error : Opening and ending tag mismatch: name line 2 "
                         "and nam\n  <name>x</nam>\n               ^\n")
        self.assertIn("xmlParseEntityRef: no name", self.message("<a>A & B</a>"))
        self.assertIn("Entity 'nbsp' not defined", self.message("<a>&nbsp;</a>"))
        self.assertIn("Couldn't find end of Start Tag u line 1", self.message("<a><u t=x></u></a>"))
        self.assertIn("Premature end of data in tag a line 1\n\n^\n", self.message("<a>\n"))
        self.assertIn("Extra content", self.message("<a/><b/>"))
        self.assertIn("CData section not finished\n\n", self.message("<a><![CDATA[m\ufeff"))
        self.assertLessEqual(self.message("<a>" + "<" * 10000).count("Entity: line"),
                             tool.MAX_XML_ERRORS)

    def test_encodings_as_appstream_reads_them(self):
        body = '<?xml version="1.0" encoding="%s"?><a>\u00e9</a>'
        self.assertIsNone(self.message((body % "UTF-8").encode()))
        self.assertIn("not proper UTF-8", self.message((body % "ISO-8859-1").encode("latin-1")))
        self.assertIn("Start tag expected", self.message((body % "UTF-16").encode("utf-16")))
        self.assertIsNone(self.message(b'<?xml version="1.0" encoding="US-ASCII"?><a/>'))
        self.assertIn("Unsupported encoding bogus", self.message((body % "bogus").encode()))

    def test_safety(self):
        secret = self.write("secret", "TOPSECRET")
        root = tool.parse_xml(('<!DOCTYPE a [<!ENTITY x SYSTEM "file://%s">]><a>&x;</a>'
                               % secret).encode())
        self.assertNotIn("TOPSECRET", root.raw())
        bomb = '<!DOCTYPE a [<!ENTITY a0 "aaaaaaaaaa">' + "".join(
            '<!ENTITY a%d "%s">' % (i, "&a%d;" % (i - 1) * 10) for i in range(1, 10)) + "]><a>&a9;</a>"
        self.assertIn("amplification", self.message(bomb))
        self.assertIn("loop", self.message('<!DOCTYPE a [<!ENTITY x "&x;">]><a>&x;</a>'))
        self.assertIn("Excessive depth", self.message("<a>" * 100000))
        self.assertIsNotNone(self.message("<a " * 100000))
        self.assertIsNotNone(self.message(b"<a>" + b"\xff" * 100000))

    def test_line_of_blank_with_crlf(self):
        data = ("<component>\r\n<id>a.b.c</id>\r\n<description><![CDATA[ ]]>\r\n<p>Text</p>"
                "\u00e9 \r\n</description>\r\n</component>\r\n")
        lines = [i.line for i in self.issues("", data=data) if i.tag == "description-spurious-text"]
        self.assertEqual(lines, [5])


class CompressionTest(Case):
    XML = b"<component><id>a.b.c</id></component>"

    def tags(self, name, data):
        issues = self.issues("", data=data, name=name)
        return {i.tag: i.hint for i in issues}

    def test_gzip(self):
        packed = gzip.compress(self.XML)
        self.assertIn("component-name-missing", self.tags("a.xml.gz", packed))
        self.assertEqual(self.tags("b.xml.gz", packed[:15])["file-read-failed"], "Need more input")
        self.assertEqual(self.tags("c.xml.gz", self.XML)["file-read-failed"], "Invalid compressed data")
        big = gzip.compress(b" " * (tool.MAX_FILE_SIZE + 10))
        self.assertIn("too large", self.tags("d.xml.gz", big)["file-read-failed"])

    @unittest.skipUnless(shutil.which("zstd"), "needs zstd")
    def test_zstd(self):
        def pack(data):
            return subprocess.run(["zstd", "-q", "-c"], input=data, capture_output=True,
                                  check=True).stdout
        packed = pack(self.XML)
        self.assertIn("component-name-missing", self.tags("a.xml.zst", packed))
        self.assertIn("component-name-missing", self.tags("noextension", packed + b"junk"))
        self.assertIn("input being empty", self.tags("b.xml.zst", packed[:12])["file-read-failed"])
        self.assertIn("Unknown frame", self.tags("c.xml.zst", self.XML)["file-read-failed"])
        big = pack(b" " * (tool.MAX_FILE_SIZE + 10))
        self.assertIn("too large", self.tags("d.xml.zst", big)["file-read-failed"])


class UnknownTest(Case):
    def test_unknown_is_ignored(self):
        clean = {i.tag for i in self.issues("")}
        issues = self.issues('<hologram x="1"/><url type="matrix">https://e.org</url>')
        self.assertEqual({i.tag for i in issues}, clean)

    def test_html_is_reported(self):
        issues = self.issues("<description><div>x</div><p>a<b>b</b><br/><A>c</A></p>"
                             "<ul><li><i>d</i></li><span/></ul></description>")
        self.assertEqual(self.found(issues, "description-markup-invalid"), [("E", "div")])
        self.assertEqual([h for _, h in self.found(issues, "description-para-markup-invalid")],
                         ["b", "br", "A", "i"])
        self.assertEqual(self.found(issues, "description-enum-item-invalid"), [("E", "span")])

    def test_misspellings(self):
        issues = self.issues('<updatecontact>a@b.c</updatecontact><url type="homepge">https://e.org</url>'
                             '<releases><release version="1" date="2024-01-01" urgancy="low"/></releases>'
                             '<requires><contorl>pointing</contorl><control>keybaord</control></requires>')
        self.assertEqual([h for _, h in self.found(issues, "name-possibly-misspelled")], [
            "updatecontact (did you mean <update_contact>?)",
            "url/@type 'homepge' (did you mean 'homepage'?)",
            "release/@urgancy (did you mean @urgency?)",
            "contorl (did you mean <control>?)",
            "control 'keybaord' (did you mean 'keyboard'?)"])
        self.assertEqual({s for s, _ in self.found(issues, "name-possibly-misspelled")}, {"I"})
        self.assertIsNone(tool.misspelling("tag", ["tags"]))
        self.assertIsNone(tool.misspelling("hologram", ["homepage"]))

    def test_notes_do_not_fail(self):
        os.makedirs(os.path.join(self.dir, "t/usr/share/metainfo"))
        os.makedirs(os.path.join(self.dir, "t/usr/share/applications"))
        metainfo = ('<component><id>%s</id><metadata_license>MIT</metadata_license><name>A</name>'
                    '<summary>Fine thing</summary><developer id="org.example"><name>Me</name>'
                    '</developer><url type="homepage">https://e.org</url><description><p>This is a '
                    'long enough first paragraph, so that nothing is said about its length at all.</p>'
                    '</description>%s</component>')
        for cid, extra in (("justaname", ""), ("my-org.example.app", ""),
                           ("org.example.a", "<updatecontact>a</updatecontact>")):
            self.write("t/usr/share/metainfo/%s.metainfo.xml" % cid, metainfo % (cid, extra))
        for strict in ([], ["--strict"]):
            code, out, _ = self.run_tool("validate-tree", "--no-net", "t", *strict)
            self.assertIn("name-possibly-misspelled", out)
            self.assertIn("I: justaname:1: cid-is-not-rdns", out)
            self.assertIn("I: my-org.example.app:1: cid-rdns-contains-hyphen", out)
            if not strict:  # other infos do fail a strict run
                self.assertEqual(code, 0, out)
        for tag, severity in (("cid-is-not-rdns", "E"), ("cid-desktopapp-is-not-rdns", "W")):
            kind = "" if severity == "E" else 'type="desktop-application"'
            self.assertEqual(self.found(self.issues("", component=kind, cid="x"), tag), [("I", "x")])
            tool.REPORT_UNKNOWN = True
            self.assertEqual(self.found(self.issues("", component=kind, cid="x"), tag),
                             [(severity, "x")])
            tool.REPORT_UNKNOWN = False

    def test_strict_ignores_advisory(self):
        issue = tool.Issue("cid-is-not-rdns", "I", None, "", None, -1, True)
        validator = tool.Validator()
        validator.per_file = {"f": [issue]}
        opts = {"strict": True, "pedantic": False, "explain": False, "color": False}
        saved, tool.out = tool.out, lambda text: None
        try:
            self.assertTrue(tool.print_result(validator, opts, False, dict.fromkeys("EWIPU", 0)))
        finally:
            tool.out = saved


class FilesTest(Case):
    def test_tree_does_not_read_outside(self):
        metainfo = os.path.join(self.dir, "t/usr/share/metainfo")
        os.makedirs(metainfo)
        self.write("outside.xml", "<component/>")
        os.symlink(os.path.join(self.dir, "outside.xml"), os.path.join(metainfo, "a.metainfo.xml"))
        validator = tool.Validator()
        validator.validate_tree(os.path.join(self.dir, "t"))
        self.assertIn("file-read-failed", [i.tag for i in validator.issues()])


if __name__ == "__main__":
    unittest.main()
