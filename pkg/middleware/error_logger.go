package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/logger"
	"github.com/rafialfauzan/layrd/pkg/response"
)

// ErrorLogger records all HTTP 4xx/5xx responses and Gin context errors into error.log.
func ErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		if status < 400 && len(c.Errors) == 0 {
			return
		}

		path := c.Request.URL.Path
		if rawQuery := c.Request.URL.RawQuery; rawQuery != "" {
			path += "?" + rawQuery
		}

		reqID, _ := c.Get(HeaderXRequestID)
		reqIDStr, _ := reqID.(string)

		msgVal, _ := c.Get(response.ContextErrorMessageKey)
		msgStr, _ := msgVal.(string)

		parts := []string{
			fmt.Sprintf("status=%d", status),
			fmt.Sprintf("method=%s", c.Request.Method),
			fmt.Sprintf("path=%s", path),
			fmt.Sprintf("ip=%s", c.ClientIP()),
			fmt.Sprintf("latency=%s", time.Since(start).Round(time.Microsecond)),
		}
		if reqIDStr != "" {
			parts = append(parts, fmt.Sprintf("req_id=%s", reqIDStr))
		}
		if msgStr != "" {
			parts = append(parts, fmt.Sprintf("message=%q", msgStr))
		}
		if len(c.Errors) > 0 {
			parts = append(parts, fmt.Sprintf("errors=%q", strings.TrimSpace(c.Errors.String())))
		}

		logger.WriteErrorFile("[HTTP] %s", strings.Join(parts, " "))
	}
}
