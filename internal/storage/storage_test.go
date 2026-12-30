package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func roundTrip(t *testing.T, store Store) {
	t.Helper()
	ctx, key, want := context.Background(), "receipts/a.png", []byte("picture")
	if err := store.Put(ctx, key, "image/png", want); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Get(ctx, key); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("second delete: %v", err)
	}
}

func TestLocal(t *testing.T) { roundTrip(t, Local(t.TempDir())) }

// A stand-in bucket: checks that requests are signed and keep the path of the endpoint, as Supabase needs.
func TestS3(t *testing.T) {
	files := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/storage/v1/s3/photos/receipts/") || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=key/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodPut:
			data, _ := io.ReadAll(r.Body)
			files[r.URL.Path] = data
			w.Header().Set("ETag", `"x"`)
		case http.MethodDelete:
			delete(files, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			data, ok := files[r.URL.Path]
			if !ok {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusNotFound)
				io.WriteString(w, `<Error><Code>NoSuchKey</Code></Error>`)
				return
			}
			w.Header().Set("ETag", `"x"`)
			w.Header().Set("Last-Modified", "Wed, 30 Dec 2026 00:00:00 GMT")
			w.Write(data)
		}
	}))
	defer server.Close()
	t.Setenv("S3_BUCKET", "photos")
	t.Setenv("S3_ENDPOINT", server.URL+"/storage/v1/s3")
	t.Setenv("S3_ACCESS_KEY", "key")
	t.Setenv("S3_SECRET_KEY", "secret")
	store, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, store)
}

func TestIncompleteBucketIsRejected(t *testing.T) {
	t.Setenv("S3_BUCKET", "photos")
	t.Setenv("S3_ENDPOINT", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("missing endpoint accepted")
	}
}
