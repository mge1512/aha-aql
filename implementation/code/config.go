// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// load-configuration: the first word, the options, the four AHA_ variables
// and the credential.

import (
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"runtime"
	"strings"
)

// Settings are the settings of the process.
type Settings struct {
	Subdomain      string
	APIKeyFile     string
	DefaultProduct string
	ReadOnly       bool
	Listen         string
	DryRun         bool
	Statement      string
	HasStatement   bool
}

// Config is the result of load-configuration.
type Config struct {
	Mode     string // stdio, http, manual
	Word     string
	Settings Settings
	Account  *Account
}

// startError is a start message: one line on standard error, exit code 2.
type startError struct{ msg string }

func (e *startError) Error() string { return e.msg }

var reSubdomain = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// validCredential matches ^[!-~]{1,4096}$.
func validCredential(s string) bool {
	if len(s) < 1 || len(s) > 4096 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '!' || s[i] > '~' {
			return false
		}
	}
	return true
}

var optionOrder = []string{"subdomain", "api-key-file", "default-product", "read-only", "listen", "dry-run", "query", "statement"}

var optionWords = map[string]map[string]bool{
	"subdomain":       {"stdio": true, "http": true, "query": true, "execute": true},
	"api-key-file":    {"stdio": true, "query": true, "execute": true},
	"default-product": {"stdio": true, "http": true, "query": true, "execute": true},
	"read-only":       {"stdio": true, "http": true, "query": true, "execute": true},
	"listen":          {"http": true},
	"dry-run":         {"execute": true},
	"query":           {"query": true},
	"statement":       {"execute": true},
}

var optionVariable = map[string]string{
	"subdomain":       "AHA_SUBDOMAIN",
	"default-product": "AHA_DEFAULT_PRODUCT",
	"read-only":       "AHA_READ_ONLY",
}

func optionsOf(word string) string {
	var out []string
	for _, k := range optionOrder {
		if optionWords[k][word] {
			out = append(out, k)
		}
	}
	return strings.Join(out, ", ")
}

// loadConfiguration is load-configuration. warn writes a warning line.
func loadConfiguration(args []string, getenv func(string) string, warn func(string)) (*Config, *startError) {
	fail := func(format string, a ...any) (*Config, *startError) {
		return nil, &startError{msg: "error: " + fmt.Sprintf(format, a...)}
	}
	// Step 1.
	word := ""
	if len(args) > 0 {
		word = args[0]
	}
	cfg := &Config{Word: word}
	switch word {
	case "stdio", "http":
		cfg.Mode = word
	case "query", "execute":
		cfg.Mode = "manual"
	default:
		return fail("unknown transport '%s'. Valid: stdio, http, query, execute", word)
	}
	// Step 2.
	opts := map[string]string{}
	type kv struct{ k, v string }
	var list []kv
	for i, a := range args[1:] {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return fail("argument %d is not key=value", i+1)
		}
		list = append(list, kv{k, v})
	}
	// Step 3.
	if word == "http" {
		for _, p := range list {
			if p.k == "api-key-file" {
				return fail("http mode has no option api-key-file. Each request brings its credential in the header Aha-Api-Key")
			}
		}
	}
	// Step 4.
	for _, p := range list {
		if !optionWords[p.k][word] {
			return fail("unknown option '%s' for %s. Options: %s", p.k, word, optionsOf(word))
		}
		if _, dup := opts[p.k]; dup {
			return fail("option '%s' is given twice", p.k)
		}
		opts[p.k] = p.v
	}
	// Step 5.
	source := map[string]string{} // key -> name for G04
	for k := range opts {
		source[k] = k
	}
	for k, v := range optionVariable {
		if _, given := opts[k]; given {
			continue
		}
		if ev := getenv(v); ev != "" {
			opts[k] = ev
			source[k] = v
		}
	}
	// Step 6.
	st := &cfg.Settings
	for _, k := range []string{"read-only", "dry-run"} {
		v, ok := opts[k]
		if !ok {
			continue
		}
		switch v {
		case "true":
			if k == "read-only" {
				st.ReadOnly = true
			} else {
				st.DryRun = true
			}
		case "false":
		default:
			return fail("%s must be true or false", source[k])
		}
	}
	if v, ok := opts["subdomain"]; ok {
		v = strings.ToLower(v)
		if !reSubdomain.MatchString(v) {
			return fail("%s must be the account name before .aha.io, for example mycompany", source["subdomain"])
		}
		st.Subdomain = v
	}
	if v, ok := opts["default-product"]; ok {
		if v == "" {
			return fail("%s must be a product key, id or name", source["default-product"])
		}
		st.DefaultProduct = v
	}
	if v, ok := opts["api-key-file"]; ok {
		if v == "" {
			return fail("api-key-file must be a file path")
		}
		st.APIKeyFile = v
	}
	if word == "http" {
		st.Listen = "127.0.0.1:8080"
		if v, ok := opts["listen"]; ok {
			st.Listen = v
		}
		host, _, err := net.SplitHostPort(st.Listen)
		if err != nil {
			host = st.Listen
		}
		ip := net.ParseIP(strings.Trim(host, "[]"))
		if !(strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())) {
			warn("warning: the listen address is not a loopback address. Every request has a credential: put a TLS endpoint in front of the server")
		}
	}
	if v, ok := opts["query"]; ok {
		st.Statement, st.HasStatement = v, true
	}
	if v, ok := opts["statement"]; ok {
		st.Statement, st.HasStatement = v, true
	}
	// Step 7.
	if word == "http" {
		if getenv("AHA_API_KEY") != "" {
			warn("warning: AHA_API_KEY is not read in http mode. Each request brings its credential in the header Aha-Api-Key")
		}
		return cfg, nil
	}
	// Step 8.
	if st.Subdomain == "" {
		return fail("no Aha! account. Use subdomain=NAME or set AHA_SUBDOMAIN")
	}
	// Step 9.
	if st.APIKeyFile != "" {
		p := st.APIKeyFile
		fi, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				return fail("no usable credential in %s: no such file", p)
			}
			return fail("no usable credential in %s: cannot be read", p)
		}
		if !fi.Mode().IsRegular() {
			return fail("no usable credential in %s: not a regular file", p)
		}
		f, err := os.Open(p)
		if err != nil {
			return fail("no usable credential in %s: cannot be read", p)
		}
		defer f.Close()
		if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
			return fail("%s can be read by other users. Run: chmod 600 %s", p, p)
		}
		buf, err := io.ReadAll(io.LimitReader(f, 4097))
		if err != nil {
			return fail("no usable credential in %s: cannot be read", p)
		}
		cred := strings.TrimSpace(string(buf))
		if cred == "" {
			return fail("no usable credential in %s: empty", p)
		}
		if !validCredential(cred) {
			return fail("no usable credential in %s: not a single value of at most 4096 printable characters", p)
		}
		cfg.Account = &Account{Subdomain: st.Subdomain, Credential: cred}
		return cfg, nil
	}
	// Step 10.
	cred := strings.TrimSpace(getenv("AHA_API_KEY"))
	if cred == "" {
		return fail("no credential. Use api-key-file=PATH or set AHA_API_KEY")
	}
	if !validCredential(cred) {
		return fail("no usable credential in AHA_API_KEY: not a single value of at most 4096 printable characters")
	}
	cfg.Account = &Account{Subdomain: st.Subdomain, Credential: cred}
	return cfg, nil
}
