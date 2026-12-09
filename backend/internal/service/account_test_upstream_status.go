package service

import (
	"strconv"
	"strings"
)

// extractUpstreamHTTPStatus recovers an upstream HTTP status code from an account
// test error message.
//
// The test service formats every upstream failure as text, e.g.
//
//	API returned 403: {"error":...}
//	Chat Completions API (/v1/chat/completions) returned 502: <body>
//	Grok videos API returned 400: <body>
//	crs login failed: status=401 body=...
//
// Parsing here keeps a single source of truth for both the SSE event and the
// health sweep classifier, so they can never disagree about what a failure was.
//
// Only plausible HTTP status codes (100..599) are returned; anything else means
// "no upstream response" (transport error, local validation, timeout).
func extractUpstreamHTTPStatus(message string) (int, bool) {
	for _, marker := range []string{"returned ", "status=", "status ", "HTTP "} {
		idx := 0
		for {
			found := strings.Index(message[idx:], marker)
			if found < 0 {
				break
			}
			start := idx + found + len(marker)
			if status, ok := leadingStatusCode(message[start:]); ok {
				return status, true
			}
			idx = start
		}
	}
	return 0, false
}

// leadingStatusCode reads a 3-digit HTTP status code at the start of s.
func leadingStatusCode(s string) (int, bool) {
	if len(s) < 3 {
		return 0, false
	}
	for i := 0; i < 3; i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	// Reject longer digit runs such as "4001" or "1200".
	if len(s) > 3 && s[3] >= '0' && s[3] <= '9' {
		return 0, false
	}
	status, err := strconv.Atoi(s[:3])
	if err != nil || status < 100 || status > 599 {
		return 0, false
	}
	return status, true
}

// scanFailureTextMatches returns every 3-digit number that appears right after a
// status marker. Used only by diagnostics: if a failure classified as "other"
// still mentions a code, the service logs it so real-world texts can be folded
// into the parser deliberately rather than guessed at.
func scanFailureTextMatches(message string) []int {
	out := make([]int, 0, 2)
	for _, marker := range []string{"returned ", "status=", "status ", "HTTP ", "code "} {
		idx := 0
		for {
			found := strings.Index(message[idx:], marker)
			if found < 0 {
				break
			}
			start := idx + found + len(marker)
			if status, ok := leadingStatusCode(message[start:]); ok {
				out = append(out, status)
			}
			idx = start
		}
	}
	return out
}
