package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func BadRequest(c *gin.Context, message string) {
	if message == "" {
		c.Status(http.StatusBadRequest)
		return
	}
	Error(c, http.StatusBadRequest, message)
}

func InvalidRequestBody(c *gin.Context) {
	BadRequest(c, "invalid request body")
}

func ServerError(c *gin.Context, message string) {
	if message == "" {
		c.Status(http.StatusInternalServerError)
		return
	}
	Error(c, http.StatusInternalServerError, message)
}
