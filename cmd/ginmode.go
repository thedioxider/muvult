//go:build !dev

package main

import (
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
}
