package handlers

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path"

	"github.com/doteneff/bijakbudget-api/internal/storage"
	"github.com/doteneff/bijakbudget-api/internal/utils"
	"github.com/gin-gonic/gin"
)

var imageTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

// storeImage saves the image in a form field below folder and returns its key.
// It answers the request itself when the upload is refused.
func storeImage(c *gin.Context, store storage.Store, field, folder string, maxMB int64) (string, bool) {
	limit := maxMB << 20
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+64<<10)
	header, err := c.FormFile(field)
	if err != nil || header.Size > limit {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Pilih gambar berukuran maksimal %d MB", maxMB)})
		return "", false
	}
	key, err := func() (string, error) {
		file, err := header.Open()
		if err != nil {
			return "", err
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			return "", err
		}
		// The type is taken from the bytes, never from the client's file name or header.
		kind := http.DetectContentType(data)
		ext, ok := imageTypes[kind]
		if !ok {
			return "", nil
		}
		name, err := utils.RandomString(utils.Readable, 32)
		if err != nil {
			return "", err
		}
		key := folder + "/" + name + ext
		return key, store.Put(c.Request.Context(), key, kind, data)
	}()
	if err != nil {
		reply(c, http.StatusOK, nil, err)
		return "", false
	}
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gunakan gambar JPG, PNG, atau WebP"})
		return "", false
	}
	return key, true
}

func serveImage(c *gin.Context, store storage.Store, key, cache string) {
	data, err := store.Get(c.Request.Context(), key)
	if errors.Is(err, storage.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gambar tidak ditemukan"})
		return
	}
	if err != nil {
		reply(c, http.StatusOK, nil, err)
		return
	}
	kind := "application/octet-stream"
	for t, ext := range imageTypes {
		if ext == path.Ext(key) {
			kind = t
		}
	}
	c.Header("Cache-Control", cache)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, kind, data)
}

// removeImage is best effort: a leftover file must not fail the request that replaced it.
func removeImage(c *gin.Context, store storage.Store, key string) {
	if err := store.Delete(c.Request.Context(), key); err != nil {
		log.Printf("removing %s: %v", key, err)
	}
}
