package auth

import (
	"context"
	"net/http"
)

type UserLookup func(context.Context, int64) (bool, error)

// Check provides one authentication path for both page and JSON redirects.
func (s *Sessions) Check(r *http.Request, userExists UserLookup) (bool, error) {
	id, err := s.UserID(r)
	if err != nil {
		return false, nil
	}
	return userExists(r.Context(), id)
}
