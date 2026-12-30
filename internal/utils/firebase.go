package utils

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const firebaseKeysURL = "https://www.googleapis.com/service_accounts/v1/jwk/securetoken@system.gserviceaccount.com"

type FirebaseIdentity struct {
	Email         string
	EmailVerified bool
	Name          string
	Provider      string // e.g. "yahoo.com"
}

var firebaseKeys struct {
	sync.Mutex
	keys    map[string]*rsa.PublicKey
	expires time.Time
}

func firebaseKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	firebaseKeys.Lock()
	defer firebaseKeys.Unlock()

	if time.Now().After(firebaseKeys.expires) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, firebaseKeysURL, nil)
		if err != nil {
			return nil, err
		}
		res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("fetching Firebase keys: %s", res.Status)
		}
		var body struct {
			Keys []struct{ Kid, N, E string }
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			return nil, err
		}
		keys := map[string]*rsa.PublicKey{}
		for _, k := range body.Keys {
			n, errN := base64.RawURLEncoding.DecodeString(k.N)
			e, errE := base64.RawURLEncoding.DecodeString(k.E)
			if errN != nil || errE != nil {
				continue
			}
			keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		}
		firebaseKeys.keys, firebaseKeys.expires = keys, time.Now().Add(time.Hour)
	}

	if key, ok := firebaseKeys.keys[kid]; ok {
		return key, nil
	}
	return nil, errors.New("unknown signing key")
}

// VerifyFirebaseToken checks a Firebase Authentication ID token for the given project.
func VerifyFirebaseToken(ctx context.Context, token, projectID string) (*FirebaseIdentity, error) {
	if projectID == "" {
		return nil, errors.New("FIREBASE_PROJECT_ID is not configured")
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Firebase      struct {
			SignInProvider string `json:"sign_in_provider"`
		} `json:"firebase"`
		jwt.RegisteredClaims
	}
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return firebaseKey(ctx, kid)
	},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(projectID),
		jwt.WithIssuer("https://securetoken.google.com/"+projectID),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if claims.Subject == "" || claims.Email == "" {
		return nil, errors.New("token has no subject or email")
	}
	return &FirebaseIdentity{claims.Email, claims.EmailVerified, claims.Name, claims.Firebase.SignInProvider}, nil
}
