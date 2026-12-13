package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	errs "github.com/Nurlan270/task-tracker-go/gateway/internal/errors"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/message"
)

func SecurityHeaders(trustedHosts []string) gin.HandlerFunc {
	allowedHosts := make(map[string]struct{}, len(trustedHosts))

	for _, host := range trustedHosts {
		allowedHosts[strings.ToLower(host)] = struct{}{}
	}

	return func(c *gin.Context) {
		host := strings.ToLower(c.Request.Host)
		if _, ok := allowedHosts[host]; !ok {
			//	Request Host header is not in the trusted hosts list, abort
			http.AbortWithErr(c, errs.New(errs.CodeInvalidArgument, message.ErrHostMalformed))
			return
		}

		//	Set security headers
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header(
			"Content-Security-Policy",
			"default-src 'self'; connect-src *; font-src *; script-src-elem * 'unsafe-inline'; img-src * data:; style-src * 'unsafe-inline';",
		)
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin")
		c.Header(
			"Permissions-Policy",
			"geolocation=(),midi=(),sync-xhr=(),microphone=(),camera=(),magnetometer=(),gyroscope=(),fullscreen=(self),payment=()",
		)

		c.Next() // Continue
	}
}
