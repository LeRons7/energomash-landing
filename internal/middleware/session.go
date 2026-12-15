package middleware

import (
	"github.com/gorilla/sessions"
)

var SessionStore = sessions.NewCookieStore([]byte("super-secret-key-change-me-1234567890"))
