package mcp

import (
	"strings"
	"testing"
)

func TestRedactArgsCoversAllSensitiveForms(t *testing.T) {
	rawArgs := []string{
		"serve",
		"--parent-pid", "43210",
		"--server-token", "dimo_secret_token_998877",
		"--api-key=sk_live_secret_value",
		"Bearer", "jwt_bearer_token_abc",
		"Bearer inline_bearer_xyz",
		"https://alice:topsecret@mcp.example.com/sse?token=qry123&mode=fast",
		"ghp_1234567890abcdef1234567890abcdef",
		"--safe-flag", "plain-value",
		"--vault-token", "${secret:MY_API_TOKEN}",
	}

	got, count := RedactArgs(rawArgs)
	if count != 6 {
		t.Fatalf("redacted count = %d, want 6; got=%v", count, got)
	}
	joined := strings.Join(got, " ")
	for _, secret := range []string{
		"dimo_secret_token_998877",
		"sk_live_secret_value",
		"jwt_bearer_token_abc",
		"inline_bearer_xyz",
		"topsecret",
		"qry123",
		"ghp_1234567890abcdef",
	} {
		if strings.Contains(joined, secret) {
			t.Fatalf("secret %q leaked in redacted args: %s", secret, joined)
		}
	}
	if !strings.Contains(joined, "--server-token "+RedactedMask) {
		t.Fatalf("expected --server-token masked, got %s", joined)
	}
	if !strings.Contains(joined, "--api-key="+RedactedMask) {
		t.Fatalf("expected --api-key= masked, got %s", joined)
	}
	if !strings.Contains(joined, "--safe-flag plain-value") {
		t.Fatalf("non-sensitive arg was unexpectedly modified: %s", joined)
	}
	if !strings.Contains(joined, "${secret:MY_API_TOKEN}") {
		t.Fatalf("secret placeholder should be preserved: %s", joined)
	}
}

func TestRedactURLAndHeadersAndDiff(t *testing.T) {
	redactedURL, changed := RedactURL("https://user:superpw@api.example.com/mcp?api_key=abc999&version=2")
	if !changed {
		t.Fatal("expected URL to be redacted")
	}
	if strings.Contains(redactedURL, "superpw") || strings.Contains(redactedURL, "abc999") {
		t.Fatalf("URL secret leaked: %s", redactedURL)
	}
	if !strings.Contains(redactedURL, "version=2") {
		t.Fatalf("safe query param lost: %s", redactedURL)
	}

	hdrs, count := RedactHeaders(map[string]string{
		"Authorization": "Bearer super_secret_bearer",
		"X-API-Key":     "key_999",
		"X-Client":      "skill-king",
	})
	if count != 2 {
		t.Fatalf("header redaction count = %d, want 2", count)
	}
	if hdrs["Authorization"] != "Bearer "+RedactedMask {
		t.Fatalf("Authorization = %q", hdrs["Authorization"])
	}
	if hdrs["X-API-Key"] != RedactedMask {
		t.Fatalf("X-API-Key = %q", hdrs["X-API-Key"])
	}
	if hdrs["X-Client"] != "skill-king" {
		t.Fatalf("X-Client = %q", hdrs["X-Client"])
	}

	diff := `--- /tmp/mcp.json
+++ /tmp/mcp.json
@@ -1,5 +1,6 @@
 {
+  "args": ["--server-token", "raw_dimo_tok_123"],
+  "env": {
+    "OPENAI_API_KEY": "sk-raw-openai-999"
+  },
+  "url": "https://u:pw@host.dev/sse?token=qtok_888"
 }`
	redactedDiff := RedactDiffText(diff)
	for _, secret := range []string{"raw_dimo_tok_123", "sk-raw-openai-999", "pw@host", "qtok_888"} {
		if strings.Contains(redactedDiff, secret) {
			t.Fatalf("secret %q leaked in diff:\n%s", secret, redactedDiff)
		}
	}
}
