package todo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"
)

func TestHMACGatewayVerifier(t *testing.T) {
	v := NewHMACGatewayVerifier("secret")
	identity := Identity{TenantID: 9, CreatorID: "u-1"}

	header := http.Header{}
	if err := v.Verify(header, identity); err == nil {
		t.Fatalf("expected error for missing signature")
	}

	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write([]byte("u-1\n9"))
	header.Set(HeaderSignature, hex.EncodeToString(mac.Sum(nil)))
	if err := v.Verify(header, identity); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}

	if err := v.Verify(header, Identity{TenantID: 10, CreatorID: "u-1"}); err == nil {
		t.Fatalf("expected tampered tenant to fail verification")
	}
}

func TestApplyDSNTimeouts(t *testing.T) {
	dsn := "user:pass@tcp(127.0.0.1:3306)/todo?charset=utf8mb4"
	out := ApplyDSNTimeouts(dsn, DBWriteTimeout)
	if out == dsn {
		t.Fatalf("expected timeouts to be applied: %s", out)
	}
	if !containsAll(out, "timeout=1s", "readTimeout=1s", "writeTimeout=1s") {
		t.Fatalf("expected 1s timeouts in DSN, got %s", out)
	}
	explicit := "user:pass@tcp(127.0.0.1:3306)/todo?timeout=3s"
	if got := ApplyDSNTimeouts(explicit, DBWriteTimeout); !containsAll(got, "timeout=3s") {
		t.Fatalf("explicit timeout overwritten: %s", got)
	}
	if got := ApplyDSNTimeouts("::invalid::", DBWriteTimeout); got != "::invalid::" {
		t.Fatalf("invalid dsn should be returned unchanged, got %s", got)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
