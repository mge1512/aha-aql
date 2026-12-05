// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// aha-request: every request of the server to Aha! goes through this file.

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultLimit = 50
	maxLimit     = 200
	maxPages     = 15
	pageSize     = 200
	maxInValues  = 20
	maxListed    = 30
	maxIDEcho    = 42
)

// Account is what one tool call runs with.
type Account struct {
	Subdomain  string
	Credential string
}

// Failure kinds of the AhaAPI.
const (
	fNotFound = iota + 1
	fNotAuthorized
	fRateLimited
	fUnreachable
	fRejected
)

// Unreachable causes.
const (
	cNoAnswer = iota + 1
	cCertificate
	cProxy
	cConnection
)

// ApiFailure is a failure of one operation of the AhaAPI.
type ApiFailure struct {
	Kind   int
	Status int
	Text   string
	Cause  int
	Method string
	Route  string
}

func (f *ApiFailure) Error() string { return "aha failure" }

var errProxyRefused = errors.New("the proxy did not open the tunnel")

// httpClient is shared by the process, so that a connection to Aha!, also
// through the tunnel of a proxy, stays open for later requests. It carries
// no credential: every request has its own headers.
var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   60 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		OnProxyConnectResponse: func(ctx context.Context, proxyURL *url.URL, req *http.Request, res *http.Response) error {
			if res.StatusCode != http.StatusOK {
				return errProxyRefused
			}
			return nil
		},
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
}

// sleepFn waits; replaced by nothing in tests (the server has no hooks).
var sleepFn = time.Sleep

// encodeRoute percent-encodes the values that replace route parameters.
func buildRoute(tmpl string, params map[string]string) string {
	out := tmpl
	for k, v := range params {
		out = strings.ReplaceAll(out, "{"+k+"}", url.PathEscape(v))
	}
	return out
}

// classify turns a transport error into an Unreachable cause.
func classify(err error) int {
	var cv *tls.CertificateVerificationError
	var ua x509.UnknownAuthorityError
	var hn x509.HostnameError
	var ci x509.CertificateInvalidError
	if errors.As(err, &cv) || errors.As(err, &ua) || errors.As(err, &hn) || errors.As(err, &ci) {
		return cCertificate
	}
	if errors.Is(err, errProxyRefused) {
		return cProxy
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "proxyconnect" {
		return cProxy
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return cNoAnswer
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return cNoAnswer
	}
	return cConnection
}

// ahaRequest sends one request and returns the body of a successful answer
// (nil for an answer without body) or an ApiFailure.
func ahaRequest(acct Account, method, route string, params url.Values, body any) ([]byte, int, *ApiFailure) {
	addr := "https://" + acct.Subdomain + ".aha.io/api/v1" + route
	if len(params) > 0 {
		addr += "?" + params.Encode()
	}
	var payload []byte
	if body != nil {
		payload = []byte(jsonText(body))
	}
	fail := func(kind int) *ApiFailure { return &ApiFailure{Kind: kind, Method: method, Route: route} }
	for attempt := 1; ; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		var rd io.Reader
		if payload != nil {
			rd = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, addr, rd)
		if err != nil {
			cancel()
			f := fail(fUnreachable)
			f.Cause = cConnection
			return nil, 0, f
		}
		req.Header.Set("Authorization", "Bearer "+acct.Credential)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "mcp-server-aha-aql/"+serverVersion+" (https://github.com/mge1512/aha-aql)")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			cancel()
			f := fail(fUnreachable)
			f.Cause = classify(err)
			return nil, 0, f
		}
		data, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()
		if rerr != nil {
			f := fail(fUnreachable)
			f.Cause = classify(rerr)
			return nil, 0, f
		}
		st := resp.StatusCode
		switch {
		case st == 429:
			if attempt >= 3 {
				f := fail(fRateLimited)
				f.Status = 429
				return nil, st, f
			}
			wait := 5 * time.Second
			if h := resp.Header.Get("X-Ratelimit-Reset"); h != "" {
				if reset, err := strconv.ParseFloat(strings.TrimSpace(h), 64); err == nil {
					d := time.Until(time.Unix(0, int64(reset*1e9)))
					secs := time.Duration(int64(d.Seconds()+0.999)) * time.Second
					if secs < time.Second {
						secs = time.Second
					}
					if secs > 30*time.Second {
						secs = 30 * time.Second
					}
					wait = secs
				}
			}
			sleepFn(wait)
			continue
		case st >= 300 && st <= 399:
			f := fail(fRejected)
			f.Status, f.Text = st, string(data)
			return nil, st, f
		case st == 401 || st == 403:
			f := fail(fNotAuthorized)
			f.Status = st
			return nil, st, f
		case st == 404:
			f := fail(fNotFound)
			f.Status = st
			return nil, st, f
		case st < 200 || st > 299:
			f := fail(fRejected)
			f.Status, f.Text = st, string(data)
			return nil, st, f
		}
		return data, st, nil
	}
}

// decodeObject reads a JSON object; numbers stay json.Number.
func decodeObject(data []byte) (map[string]any, bool) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	m, ok := v.(map[string]any)
	return m, ok
}

func rejected(method, route string, status int, text string) *ApiFailure {
	return &ApiFailure{Kind: fRejected, Status: status, Text: text, Method: method, Route: route}
}

// apiJSON sends a request whose answer must be a JSON object.
func apiJSON(acct Account, method, route string, params url.Values, body any) (map[string]any, *ApiFailure) {
	data, st, f := ahaRequest(acct, method, route, params, body)
	if f != nil {
		return nil, f
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, rejected(method, route, st, "the answer is not JSON")
	}
	m, ok := decodeObject(data)
	if !ok {
		var any0 any
		if json.Unmarshal(data, &any0) != nil {
			return nil, rejected(method, route, st, "the answer is not JSON")
		}
		return nil, rejected(method, route, st, "the answer has an unknown form")
	}
	m["\x00status"] = st
	return m, nil
}

func unknownForm(method, route string, m map[string]any) *ApiFailure {
	st, _ := m["\x00status"].(int)
	return rejected(method, route, st, "the answer has an unknown form")
}

// ListPage is one page of a list.
type ListPage struct {
	Records      []map[string]any
	TotalRecords int
	TotalPages   int
}

func lastPart(route string) string {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	return parts[len(parts)-1]
}

// apiList is ApiList.
func apiList(acct Account, route string, params url.Values) (*ListPage, *ApiFailure) {
	m, f := apiJSON(acct, "GET", route, params, nil)
	if f != nil {
		return nil, f
	}
	raw, ok := m[lastPart(route)].([]any)
	if !ok {
		return nil, unknownForm("GET", route, m)
	}
	page := &ListPage{}
	for _, r := range raw {
		rec, ok := r.(map[string]any)
		if !ok {
			return nil, unknownForm("GET", route, m)
		}
		page.Records = append(page.Records, rec)
	}
	if p, ok := m["pagination"]; ok {
		po, ok := p.(map[string]any)
		if !ok {
			return nil, unknownForm("GET", route, m)
		}
		tr, ok1 := toNumber(po["total_records"])
		tp, ok2 := toNumber(po["total_pages"])
		if !ok1 || !ok2 {
			return nil, unknownForm("GET", route, m)
		}
		page.TotalRecords, page.TotalPages = int(tr), int(tp)
	} else {
		page.TotalRecords, page.TotalPages = len(page.Records), 1
	}
	return page, nil
}

// apiRecord is ApiGet, ApiCreate or ApiUpdate for one record: the answer has
// the record in the member named member.
func apiRecord(acct Account, method, route, member string, body any) (map[string]any, *ApiFailure) {
	m, f := apiJSON(acct, method, route, nil, body)
	if f != nil {
		return nil, f
	}
	rec, ok := m[member].(map[string]any)
	if !ok {
		return nil, unknownForm(method, route, m)
	}
	return rec, nil
}

// apiGetList is ApiGet for an answer with a list in a member (workflows,
// options).
func apiGetList(acct Account, route, member string) ([]map[string]any, *ApiFailure) {
	m, f := apiJSON(acct, "GET", route, nil, nil)
	if f != nil {
		return nil, f
	}
	raw, ok := m[member].([]any)
	if !ok {
		return nil, unknownForm("GET", route, m)
	}
	var out []map[string]any
	for _, r := range raw {
		o, ok := r.(map[string]any)
		if !ok {
			return nil, unknownForm("GET", route, m)
		}
		out = append(out, o)
	}
	return out, nil
}

// apiDelete is ApiDelete.
func apiDelete(acct Account, route string) *ApiFailure {
	_, _, f := ahaRequest(acct, "DELETE", route, nil, nil)
	return f
}

// path gives the value at a source a.b of an API record.
func path(rec map[string]any, source string) any {
	if source == "" {
		return nil
	}
	var cur any = rec
	for _, p := range strings.Split(source, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[p]
		if !ok {
			return nil
		}
	}
	return cur
}

// digits gives the text of an id that Aha! writes as a number or a string.
func digits(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return formatNumber(x)
	}
	return ""
}
