// Package sessiontool stores business data on realtime sessions.
package sessiontool

import (
	"api/internal/frameworks/realtime"
	"api/internal/model"
)

const userKey = "user"

// SetUser attaches the logged-in user to the session.
func SetUser(s realtime.Session, u model.User) {
	s.Set(userKey, u)
}

// GetUser returns the logged-in user, or a guest when the session has not logged in.
func GetUser(s realtime.Session) model.User {
	if v, ok := s.Get(userKey); ok {
		if u, ok := v.(model.User); ok {
			return u
		}
	}
	return model.User{Name: "guest"}
}
