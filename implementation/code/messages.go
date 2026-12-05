// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// error-messages: the texts of the failed requests. The other messages are
// written where they are given, from the tables of error-messages.

import (
	"fmt"
	"strings"
)

// msgX02 is the message for Aha! that cannot be reached.
func msgX02(f *ApiFailure, subdomain string) string {
	host := subdomain + ".aha.io"
	var reason string
	switch f.Cause {
	case cNoAnswer:
		reason = "no answer within 60 seconds"
	case cCertificate:
		reason = "the certificate of " + host + " could not be verified"
	case cProxy:
		reason = "the proxy did not open a connection to " + host
	default:
		reason = "the connection to " + host + " failed"
	}
	hint := ""
	if (f.Method == "POST" || f.Method == "PUT" || f.Method == "DELETE") && f.Cause != cCertificate && f.Cause != cProxy {
		hint = " The change may have been made. Read the record before you send the statement again."
	}
	return "cannot reach Aha!: " + reason + "." + hint
}

// msgX03 is the message for another error of Aha! (also W30).
func msgX03(f *ApiFailure) string {
	text := f.Text
	if strings.TrimSpace(text) == "" {
		text = "(no text)"
	} else if r := []rune(text); len(r) > 300 {
		text = string(r[:300])
	}
	return fmt.Sprintf("aha: API error (status %d) on %s %s: %s", f.Status, f.Method, f.Route, text)
}

// msgX04 is the message for a credential that Aha! does not accept.
func msgX04(status int, subdomain string) string {
	return fmt.Sprintf("Aha! refused the request (status %d): the API key is not valid for the account %s, or it has no permission for this record. Repeating the statement does not help.", status, subdomain)
}

// msgA02 is the message for unknown parameters of a tool call.
func (s *Session) msgA02(tool, param string, unknown []string) string {
	hint := ""
	for _, n := range unknown {
		if tool == "query" && n == "product" {
			hint = fmt.Sprintf(" Name the product inside the statement: ... WHERE product = '%s'", s.key())
			break
		}
	}
	if hint == "" {
		for _, n := range unknown {
			switch n {
			case "query", "statement", "aql", "sql":
				hint = " Pass the statement as " + param + "."
			}
			if hint != "" {
				break
			}
		}
	}
	return fmt.Sprintf("tool %s has one parameter: %s (one AQL statement). It does not accept: %s.%s", tool, param, strings.Join(sortedStrings(unknown), ", "), hint)
}
