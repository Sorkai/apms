package utils

import "github.com/gin-gonic/gin"

// JSONSuccess sends a standard success response envelope.
func JSONSuccess(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{
		"success": true,
		"data":    data,
	})
}

// JSONError sends a standard error response envelope.
func JSONError(c *gin.Context, status int, errMsg string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   errMsg,
	})
}
