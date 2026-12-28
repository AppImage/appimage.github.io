// The network checks. Metainfo files come from untrusted AppImages and name
// arbitrary URLs, so only http and https are spoken, only to public addresses
// (checked for the address that is actually connected to, also after
// redirects), with limits on time, size and number of requests. Proxy variables
// are not used: through a proxy the address could not be checked.

package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	netRequestSeconds = 60 * time.Second
	netTotalSeconds   = 300 * time.Second
	netMaxRequests    = 500
	netMaxDownload    = maxFileSize
)

const (
	netMaxRedirects = 8
	netRetries      = 3
	netMaxHeaders   = 64 * 1024
	netUserAgent    = "appstream/" + asVersion + " libcurl-compatible"
	netLimitMessage = "Failed to download file: the network limit of the validator was reached"
	// only for tests: addresses that may be connected to although not public
	netTestAllow = "APPSTREAMCLI_TEST_ALLOW_ADDRESS"
	netFailed    = "Failed to download file: "
)

func prefixes(list ...string) []netip.Prefix {
	var out []netip.Prefix
	for _, s := range list {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

var (
	blockedV4 = prefixes("0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16",
		"172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4")
	// IPv6: only global unicast, without the parts of it that are special or tunnel IPv4
	globalV6  = netip.MustParsePrefix("2000::/3")
	blockedV6 = prefixes("2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20")
)

func addressAllowed(address string) bool {
	for _, a := range strings.Split(os.Getenv(netTestAllow), ",") {
		if a == address {
			return true
		}
	}
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	blocked := blockedV4
	if !ip.Is4() {
		if !globalV6.Contains(ip) {
			return false
		}
		blocked = blockedV6
	}
	for _, p := range blocked {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

type netError struct {
	message string
	retry   bool
}

func (e *netError) Error() string { return e.message }

func netFail(format string, args ...interface{}) *netError {
	return &netError{message: netFailed + fmt.Sprintf(format, args...)}
}

func removeDotSegments(path string) string {
	var out []string
	var segments []string
	if parts := strings.Split(path, "/"); len(parts) > 1 {
		segments = parts[1:]
	}
	for i, segment := range segments {
		if segment == "." || segment == ".." {
			if segment == ".." && len(out) > 0 {
				out = out[:len(out)-1]
			}
			if i == len(segments)-1 {
				out = append(out, "")
			}
		} else {
			out = append(out, segment)
		}
	}
	return "/" + strings.Join(out, "/")
}

var (
	netHexPartRe   = regexp.MustCompile(`^0[xX][0-9a-fA-F]+$`)
	netOctalPartRe = regexp.MustCompile(`^0[0-7]*$`)
	netDecPartRe   = regexp.MustCompile(`^[1-9][0-9]*$`)
	netSchemeRe    = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*)://`)
	netAbsoluteRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	netIpv6HostRe  = regexp.MustCompile(`^[0-9A-Fa-f:.]+$`)
	netHostRe      = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	netPortRe      = regexp.MustCompile(`^[0-9]{1,5}$`)
)

// numericIPv4 reads the other spellings of an IPv4 address that inet_aton() knows.
func numericIPv4(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return host
	}
	var values []uint64
	for _, part := range parts {
		var v uint64
		var err error
		switch {
		case netHexPartRe.MatchString(part):
			v, err = strconv.ParseUint(part[2:], 16, 64)
		case netOctalPartRe.MatchString(part):
			v, err = strconv.ParseUint(part, 8, 64)
		case netDecPartRe.MatchString(part):
			v, err = strconv.ParseUint(part, 10, 64)
		default:
			return host
		}
		if err != nil {
			return host
		}
		values = append(values, v)
	}
	n := len(values)
	if values[n-1] >= uint64(1)<<(8*(5-n)) {
		return host
	}
	number := values[n-1]
	for i, v := range values[:n-1] {
		if v > 255 {
			return host
		}
		number += v << (24 - 8*i)
	}
	return fmt.Sprintf("%d.%d.%d.%d", number>>24&255, number>>16&255, number>>8&255, number&255)
}

type parsedURL struct {
	scheme, host, authority, target string
	port                            int
}

func splitURL(url string) (parsedURL, *netError) {
	var u parsedURL
	for i := 0; i < len(url); i++ {
		if url[i] <= ' ' || url[i] == 0x7f {
			return u, netFail("URL rejected: Malformed input to a URL function")
		}
	}
	rest := url
	lower := strings.ToLower(url)
	if m := netSchemeRe.FindStringSubmatch(url); m != nil {
		u.scheme, rest = strings.ToLower(m[1]), url[len(m[0]):]
		// curl accepts up to two slashes too many
		if strings.HasPrefix(rest, "//") {
			rest = rest[2:]
		} else if strings.HasPrefix(rest, "/") {
			rest = rest[1:]
		}
	} else if strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "file:") {
		u.scheme, rest = lower[:strings.IndexByte(lower, ':')], ""
	} else {
		u.scheme = "http"
	}
	if u.scheme != "http" && u.scheme != "https" {
		return u, netFail(`Protocol "%s" not supported or disabled in libcurl`, u.scheme)
	}
	authority, target := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, target = rest[:i], rest[i:]
	}
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		authority = authority[i+1:]
	}
	u.authority = authority
	host, port := authority, ""
	if strings.HasPrefix(authority, "[") {
		i := strings.IndexByte(authority, ']')
		if i < 0 {
			return u, netFail("URL rejected: Bad IPv6 address")
		}
		host, port = authority[1:i], authority[i+1:]
		if port != "" && !strings.HasPrefix(port, ":") {
			return u, netFail("URL rejected: Bad IPv6 address")
		}
		port = strings.TrimPrefix(port, ":")
		if !netIpv6HostRe.MatchString(host) {
			return u, netFail("URL rejected: Bad IPv6 address")
		}
	} else if i := strings.IndexByte(authority, ':'); i >= 0 {
		host, port = authority[:i], authority[i+1:]
	}
	number := 80
	if u.scheme == "https" {
		number = 443
	}
	if port != "" {
		n, err := strconv.Atoi(port)
		if !netPortRe.MatchString(port) || err != nil || n > 65535 {
			return u, netFail("URL rejected: Port number was not a decimal number between 0 and 65535")
		}
		number = n
	}
	if host == "" {
		return u, netFail("URL rejected: No host part in the URL")
	}
	if !strings.HasPrefix(authority, "[") {
		if !netHostRe.MatchString(host) {
			e := netFail("Could not resolve host: %s", host)
			e.retry = true
			return u, e
		}
		host = numericIPv4(host)
	}
	u.host, u.port = host, number
	if i := strings.IndexByte(target, '#'); i >= 0 {
		target = target[:i]
	}
	path, query := target, ""
	if i := strings.IndexByte(target, '?'); i >= 0 {
		path, query = target[:i], target[i:]
	}
	if path == "" {
		path = "/"
	}
	target = removeDotSegments(path) + query
	var b strings.Builder
	for i := 0; i < len(target); i++ {
		if target[i] < 128 {
			b.WriteByte(target[i])
		} else {
			fmt.Fprintf(&b, "%%%02X", target[i])
		}
	}
	u.target = b.String()
	return u, nil
}

func redirectURL(base, location string) string {
	u, _ := splitURL(base)
	if netAbsoluteRe.MatchString(location) {
		return location
	}
	if strings.HasPrefix(location, "//") {
		return u.scheme + ":" + location
	}
	prefix := u.scheme + "://" + u.authority
	path := u.target
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	switch {
	case strings.HasPrefix(location, "/"):
		return prefix + location
	case strings.HasPrefix(location, "?"):
		return prefix + path + location
	case strings.HasPrefix(location, "#") || location == "":
		return prefix + u.target
	}
	return prefix + path[:strings.LastIndexByte(path, '/')+1] + location
}

type connection struct {
	conn     net.Conn
	started  time.Time
	buffer   []byte
	received int
}

// fill reads more; false at the end of the stream.
func (c *connection) fill() (bool, *netError) {
	chunk := make([]byte, 65536)
	n, err := c.conn.Read(chunk)
	c.buffer = append(c.buffer, chunk[:n]...)
	c.received += n
	if n > 0 {
		return true, nil
	}
	var timeout net.Error
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &timeout) && timeout.Timeout():
		e := netFail("Operation timed out after %d milliseconds with %d bytes received",
			time.Since(c.started).Milliseconds(), c.received)
		e.retry = true
		return false, e
	case errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF):
		return false, nil
	}
	return false, netFail("Failure when receiving data from the peer")
}

// line returns the next line; ok is false at the end of the stream.
func (c *connection) line(limit int) (string, bool, *netError) {
	for {
		if i := strings.IndexByte(string(c.buffer), '\n'); i >= 0 {
			line := string(c.buffer[:i])
			c.buffer = c.buffer[i+1:]
			return strings.TrimSuffix(line, "\r"), true, nil
		}
		if len(c.buffer) > limit {
			return "", false, netFail("Too large response headers")
		}
		more, err := c.fill()
		if err != nil || !more {
			return "", false, err
		}
	}
}

var (
	netStatusRe     = regexp.MustCompile(`^[0-9]{3}$`)
	netChunkSizeRe  = regexp.MustCompile(`^[0-9A-Fa-f]{1,12}$`)
	netContentLenRe = regexp.MustCompile(`^[0-9]{1,18}$`)
)

const httpBlanks = " \t\n\r\v\f"

// readResponse returns (status, location, body); reading stops once stopAt
// (if not 0) bytes of body came.
func readResponse(c *connection, limit, stopAt int) (int, string, []byte, *netError) {
	size, status := 0, 0
	var headers map[string]string
	failed := func(e *netError) (int, string, []byte, *netError) { return 0, "", nil, e }
	for {
		for len(c.buffer) < 5 {
			more, err := c.fill()
			if err != nil {
				return failed(err)
			}
			if !more {
				break
			}
		}
		if len(c.buffer) == 0 {
			return failed(netFail("Empty reply from server"))
		}
		if !strings.HasPrefix(string(c.buffer), "HTTP/") {
			return failed(netFail("Received HTTP/0.9 when not allowed"))
		}
		first, ok, err := c.line(netMaxHeaders)
		if err != nil {
			return failed(err)
		}
		fields := strings.Fields(first)
		if !ok || len(fields) < 2 || !netStatusRe.MatchString(fields[1]) {
			return failed(netFail("Unsupported HTTP response"))
		}
		status, _ = strconv.Atoi(fields[1])
		headers = map[string]string{}
		for {
			line, ok, err := c.line(netMaxHeaders)
			if err != nil {
				return failed(err)
			}
			if !ok {
				return failed(netFail("Empty reply from server"))
			}
			if line == "" {
				break
			}
			size += len(line)
			if size > netMaxHeaders {
				return failed(netFail("Too large response headers"))
			}
			name, value := line, ""
			if i := strings.IndexByte(line, ':'); i >= 0 {
				name, value = line[:i], line[i+1:]
			}
			name = strings.ToLower(strings.Trim(name, httpBlanks))
			if _, seen := headers[name]; !seen {
				headers[name] = strings.Trim(value, httpBlanks)
			}
		}
		if status >= 200 {
			break
		}
	}
	if location := headers["location"]; location != "" && status >= 300 && status < 400 {
		return status, location, nil, nil
	}
	var body []byte
	var tooBig *netError
	// take moves up to count buffered bytes to the body; true when to stop
	take := func(count int) bool {
		body = append(body, c.buffer[:count]...)
		c.buffer = c.buffer[count:]
		if stopAt != 0 && len(body) >= stopAt {
			return true
		}
		if len(body) > limit {
			tooBig = netFail("Maximum file size exceeded")
			return true
		}
		return false
	}
	done := func() (int, string, []byte, *netError) {
		if tooBig != nil {
			return failed(tooBig)
		}
		return status, "", body, nil
	}
	outstanding := func() (int, string, []byte, *netError) {
		return failed(netFail("transfer closed with outstanding read data remaining"))
	}
	switch {
	case status == 204 || status == 304:
	case strings.Contains(strings.ToLower(headers["transfer-encoding"]), "chunked"):
		for {
			line, ok, err := c.line(netMaxHeaders)
			if err != nil {
				return failed(err)
			}
			if !ok {
				return outstanding()
			}
			if i := strings.IndexByte(line, ';'); i >= 0 {
				line = line[:i]
			}
			digits := strings.Trim(line, httpBlanks)
			if !netChunkSizeRe.MatchString(digits) {
				return failed(netFail("Illegal or missing hexadecimal sequence in chunked-encoding"))
			}
			left, _ := strconv.ParseInt(digits, 16, 64)
			if left == 0 {
				break
			}
			for left > 0 {
				if len(c.buffer) == 0 {
					more, err := c.fill()
					if err != nil {
						return failed(err)
					}
					if !more {
						return outstanding()
					}
				}
				count := len(c.buffer)
				if int64(count) > left {
					count = int(left)
				}
				left -= int64(count)
				if take(count) {
					return done()
				}
			}
			if _, ok, err := c.line(netMaxHeaders); err != nil {
				return failed(err)
			} else if !ok {
				return outstanding()
			}
		}
	case netContentLenRe.MatchString(headers["content-length"]):
		left, _ := strconv.ParseInt(headers["content-length"], 10, 64)
		for left > 0 {
			if len(c.buffer) == 0 {
				more, err := c.fill()
				if err != nil {
					return failed(err)
				}
				if !more {
					return failed(netFail("transfer closed with %d bytes remaining to read", left))
				}
			}
			count := len(c.buffer)
			if int64(count) > left {
				count = int(left)
			}
			left -= int64(count)
			if take(count) {
				break
			}
		}
	default:
		for {
			if len(c.buffer) == 0 {
				more, err := c.fill()
				if err != nil {
					return failed(err)
				}
				if !more {
					break
				}
			}
			if take(len(c.buffer)) {
				break
			}
		}
	}
	return done()
}

type netResult struct {
	body    []byte
	message string // "" if it worked
}

type netKey struct {
	url    string
	stopAt int
}

type network struct {
	requests int
	spent    time.Duration
	cache    map[netKey]netResult
}

func newNetwork() *network { return &network{cache: map[netKey]netResult{}} }

// request is one request, without following redirects.
func (n *network) request(url string, stopAt int) (int, string, []byte, *netError) {
	u, e := splitURL(url)
	if e != nil {
		return 0, "", nil, e
	}
	if n.requests >= netMaxRequests || n.spent >= netTotalSeconds {
		return 0, "", nil, &netError{message: netLimitMessage}
	}
	n.requests++
	started := time.Now()
	defer func() { n.spent += time.Since(started) }()
	limit := netRequestSeconds
	if rest := netTotalSeconds - n.spent; rest < limit {
		limit = rest
	}
	deadline := started.Add(limit)
	conn, e := connect(u.host, u.port, deadline, started)
	if e != nil {
		return 0, "", nil, e
	}
	defer conn.Close()
	conn.SetDeadline(deadline)
	if u.scheme == "https" {
		if conn, e = encrypt(conn, u.host); e != nil {
			return 0, "", nil, e
		}
	}
	head := "GET " + u.target + " HTTP/1.1\r\nHost: " + u.authority + "\r\nUser-Agent: " + netUserAgent +
		"\r\nAccept: */*\r\nConnection: close\r\n\r\n"
	if _, err := io.WriteString(conn, head); err != nil {
		return 0, "", nil, netFail("Failed sending data to the peer")
	}
	return readResponse(&connection{conn: conn, started: started}, netMaxDownload, stopAt)
}

func connect(host string, port int, deadline, started time.Time) (net.Conn, *netError) {
	unresolved := netFail("Could not resolve host: %s", host)
	unresolved.retry = true
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	found, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(found) == 0 {
		return nil, unresolved
	}
	var allowed []string
	for _, a := range found {
		if addressAllowed(a.IP.String()) {
			allowed = append(allowed, a.String())
		}
	}
	if len(allowed) == 0 {
		return nil, netFail("refusing to connect to non-public address %s", found[0].IP.String())
	}
	for _, address := range allowed {
		conn, err := (&net.Dialer{Deadline: deadline}).Dial("tcp", net.JoinHostPort(address, strconv.Itoa(port)))
		if err == nil {
			return conn, nil
		}
	}
	elapsed := time.Since(started).Milliseconds()
	var e *netError
	if !time.Now().Before(deadline) {
		e = netFail("Connection timed out after %d milliseconds", elapsed)
	} else {
		e = netFail("Failed to connect to %s port %d after %d ms: Couldn't connect to server", host, port, elapsed)
	}
	e.retry = true
	return nil, e
}

func encrypt(conn net.Conn, host string) (net.Conn, *netError) {
	secure := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	err := secure.Handshake()
	if err == nil {
		return secure, nil
	}
	var invalid x509.CertificateInvalidError
	var hostname x509.HostnameError
	var authority x509.UnknownAuthorityError
	selfSigned := func(c *x509.Certificate) bool {
		return c != nil && bytes.Equal(c.RawIssuer, c.RawSubject)
	}
	untrusted := func(c *x509.Certificate) bool {
		_, err := c.Verify(x509.VerifyOptions{})
		return err != nil
	}
	switch {
	case errors.As(err, &authority) && selfSigned(authority.Cert),
		errors.As(err, &hostname) && selfSigned(hostname.Certificate) && untrusted(hostname.Certificate):
		return conn, netFail("SSL certificate problem: self-signed certificate")
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return conn, netFail("SSL certificate problem: certificate has expired")
	case errors.As(err, &hostname):
		return conn, netFail("SSL: no alternative certificate subject name matches target host name '%s'", host)
	case errors.As(err, &invalid) || errors.As(err, &authority):
		return conn, netFail("SSL certificate problem: unable to get local issuer certificate")
	}
	return conn, netFail("SSL connect error")
}

// follow goes after redirects, retrying like appstream does.
func (n *network) follow(url string, stopAt int) netResult {
	for attempt := 0; ; attempt++ {
		current := url
		var e *netError
		var status int
		var location string
		var body []byte
		redirects := 0
		for ; redirects <= netMaxRedirects; redirects++ {
			status, location, body, e = n.request(current, stopAt)
			if e != nil || location == "" {
				break
			}
			current = redirectURL(current, location)
		}
		switch {
		case e != nil:
		case redirects > netMaxRedirects:
			e = netFail("Maximum (%d) redirects followed", netMaxRedirects)
		case status == 200:
			return netResult{body: body}
		case status == 404:
			e = &netError{message: "URL was not found on the server."}
		default:
			e = &netError{message: fmt.Sprintf("Unexpected status code: %d", status), retry: status >= 405}
		}
		if !e.retry || attempt == netRetries {
			return netResult{message: e.message}
		}
	}
}

func (n *network) get(url string, stopAt int) netResult {
	key := netKey{url, stopAt}
	r, ok := n.cache[key]
	if !ok {
		r = n.follow(url, stopAt)
		n.cache[key] = r
	}
	return r
}

// checkExists returns "", or why the URL can not be had.
func (n *network) checkExists(url string) string {
	r := n.get(url, 1024)
	if r.message == "" && len(r.body) == 0 {
		return "Retrieved file size was zero."
	}
	return r.message
}

func (n *network) download(url string) netResult { return n.get(url, 0) }
