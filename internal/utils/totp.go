package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/url"
	"time"
)

// TOTP as in RFC 6238 with the defaults every authenticator app uses: SHA-1, 6 digits, 30 s.
const totpPeriod = 30

// Readable omits characters that are easy to confuse (0/O, 1/I/L).
const Readable = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

func TOTPURL(secret, account string) string {
	return fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=BijakBudget",
		url.PathEscape("BijakBudget:"+account), secret)
}

func TOTPCode(secret string, step int64) (string, error) {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return "", err
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000), nil
}

// VerifyTOTP accepts one period of clock drift and returns the matched step.
// Steps at or before lastStep are refused so a code cannot be replayed.
func VerifyTOTP(secret, code string, lastStep int64, now time.Time) (int64, bool) {
	current := now.Unix() / totpPeriod
	for step := current - 1; step <= current+1; step++ {
		want, err := TOTPCode(secret, step)
		if err != nil {
			return 0, false
		}
		if step > lastStep && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func HashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// RandomString draws from alphabet using a cryptographic source.
func RandomString(alphabet string, n int) (string, error) {
	out := make([]byte, n)
	for i := range out {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		out[i] = alphabet[idx.Int64()]
	}
	return string(out), nil
}
