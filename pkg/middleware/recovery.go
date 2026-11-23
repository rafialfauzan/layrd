package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/logger"
	"github.com/rafialfauzan/layrd/pkg/response"
)

// Recovery handles panics cleanly and ensures API always returns a consistent JSON error
func Recovery(_ bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				reqID, _ := c.Get(HeaderXRequestID)
				reqIDStr, _ := reqID.(string)
				stack := string(debug.Stack())
				logger.Errorf("[Panic Recovered] req_id=%s method=%s path=%s error=%v\nStack trace:\n%s",
					reqIDStr, c.Request.Method, c.Request.URL.Path, err, stack)

				response.InternalError(c, "Internal Server Error", nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}
