package app

import "errors"

// Errors an AI provider implementation returns, for both resume evaluation and
// job suggestions, so the use cases can react without knowing which provider is
// used.
var (
	ErrAIRateLimited     = errors.New("ai provider is rate limited")
	ErrAIUnavailable     = errors.New("ai provider is unavailable")
	ErrAIInvalidResponse = errors.New("ai provider returned an invalid response")
)
