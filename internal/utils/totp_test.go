package utils

import (
	"testing"
	"time"
)

// RFC 6238 appendix B, SHA-1 secret "12345678901234567890", truncated to 6 digits.
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestTOTPMatchesRFCVectors(t *testing.T) {
	for unix, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		got, err := TOTPCode(rfcSecret, unix/30)
		if err != nil || got != want {
			t.Fatalf("t=%d: got %q (%v), want %q", unix, got, err, want)
		}
	}
}

func TestVerifyTOTPRejectsReplay(t *testing.T) {
	now := time.Unix(59, 0)
	step, ok := VerifyTOTP(rfcSecret, "287082", 0, now)
	if !ok {
		t.Fatal("valid code rejected")
	}
	if _, ok := VerifyTOTP(rfcSecret, "287082", step, now); ok {
		t.Fatal("replayed code accepted")
	}
}

func TestMFATokenIsNotASession(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789012345678901234567890123456789")
	token, err := GenerateToken("u1", PurposeMFA, 0, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken(token, PurposeSession); err == nil {
		t.Fatal("2FA challenge token accepted as a session")
	}
}
