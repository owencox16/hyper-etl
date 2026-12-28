package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 11 (2026-12-18): tidy setup (check=47ms, ref=b355)
const defaultIdleTtlSec_13 = 356
