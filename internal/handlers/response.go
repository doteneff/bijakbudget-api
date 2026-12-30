package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/doteneff/bijakbudget-api/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// bind decodes a JSON body, answering 400 itself when it cannot.
func bind(c *gin.Context, v any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if err := c.ShouldBindJSON(v); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data yang dikirim tidak valid"})
		return false
	}
	return true
}

// idParam rejects malformed ids before they reach the database.
func idParam(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return "", false
	}
	return id, true
}

// reply writes v, or the error. Unexpected errors are logged and not shown to the client.
func reply(c *gin.Context, status int, v any, err error) {
	if err == nil {
		if status == http.StatusNoContent {
			c.Status(status)
			return
		}
		c.JSON(status, v)
		return
	}
	var known *services.Error
	if errors.As(err, &known) {
		c.JSON(known.Status, gin.H{"error": known.Message})
		return
	}
	log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Terjadi kesalahan di server"})
}
