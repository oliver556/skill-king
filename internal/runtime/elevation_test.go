package runtime

import "testing"

func TestShellQuoteEscapesSingleQuotes(t *testing.T) {
	got := shellQuote("a'b")
	if got != `'a'"'"'b'` {
		t.Fatalf("shellQuote() = %q", got)
	}
}
