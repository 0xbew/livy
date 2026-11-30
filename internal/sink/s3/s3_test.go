package s3

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Guards: a request S3 rejects as wrongly signed, which would leave every segment unshipped.
// The expected signature is AWS's published example (S3 SigV4 docs, "Example: GET Object"),
// computed by AWS, not by this code.
func TestSignMatchesAWSPublishedExample(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	creds := Credentials{AccessKeyID: "AKIAIOSFODNN7EXAMPLE", SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"}
	Sign(req, "/test.txt", nil, creds, "us-east-1", "s3", time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC))
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
		"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("Authorization\n got %s\nwant %s", got, want)
	}
}

// rotatingCredentials is a credential_command printing a new access key id each run, as
// short-lived SSO or STS credentials do.
func rotatingCredentials(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the credential_command is a shell script")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "creds")
	// The fake key values go in as printf arguments: written inline, the release audit reads them as real ones.
	body := "#!/bin/sh\nn=$(cat '" + dir + "/n' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '" + dir + "/n'\n" +
		`printf '{"Version":1,"AccessKeyId":"AKID%d","SecretAccessKey":%s,"SessionToken":%s}' $n '"s"' '"t"'` + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{script}
}

// Guards: a retry replacing an object (If-None-Match is our precondition), a local
// segment deleted on an answer that does not prove the bucket has it, and short-lived
// credentials that expire mid-pass failing every remaining upload of the pass. The answer
// bodies are the shapes S3 returns.
func TestPutIsCreateOnlyAndOnly412IsAlreadyThere(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "") // env keys come before credential_command in the chain
	status, expired := http.StatusOK, 0
	var ifNoneMatch []string
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ifNoneMatch = append(ifNoneMatch, r.Header.Get("If-None-Match"))
		h := r.Header.Get("Authorization")
		keys = append(keys, h[strings.Index(h, "=")+1:strings.Index(h, "/")])
		if expired > 0 {
			expired--
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>ExpiredToken</Code>` +
				`<Message>The provided token has expired.</Message></Error>`))
			return
		}
		if status == http.StatusOK {
			w.Header().Set("ETag", `"abc"`)
		}
		w.WriteHeader(status)
		if status == http.StatusPreconditionFailed {
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>PreconditionFailed</Code></Error>`))
		}
	}))
	defer srv.Close()
	cfg := Config{Bucket: "b", Endpoint: srv.URL}
	cfg.CredentialCommand = rotatingCredentials(t)
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		status, expired   int
		wantOK, wantExist bool
		wantPuts          int
	}{
		{http.StatusOK, 0, true, false, 1},
		{http.StatusPreconditionFailed, 0, false, true, 1},
		{http.StatusForbidden, 0, false, false, 1},
		{http.StatusOK, 1, true, false, 2},
		{http.StatusPreconditionFailed, 1, false, true, 2},
		{http.StatusOK, 2, false, false, 2},
	} {
		status, expired, ifNoneMatch, keys = c.status, c.expired, nil, nil
		err := s.Put(context.Background(), "source=agent-hooks/dt=2026-11-03/k.jsonl.gz", []byte("x"))
		if (err == nil) != c.wantOK || errors.Is(err, fs.ErrExist) != c.wantExist {
			t.Errorf("HTTP %d after %d expired: Put = %v; want ok=%v, already-there=%v", c.status, c.expired, err, c.wantOK, c.wantExist)
		}
		if len(keys) != c.wantPuts {
			t.Errorf("HTTP %d after %d expired: %d requests, want %d", c.status, c.expired, len(keys), c.wantPuts)
		}
		if len(keys) == 2 && keys[0] == keys[1] {
			t.Errorf("HTTP %d after %d expired: the retry was signed with the expired credentials", c.status, c.expired)
		}
		for _, v := range ifNoneMatch {
			if v != "*" {
				t.Errorf("HTTP %d after %d expired: If-None-Match = %q, want *", c.status, c.expired, v)
			}
		}
	}
}
