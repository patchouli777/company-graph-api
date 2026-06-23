package mattermost

import "errors"

var (
	ErrEmptyToken = errors.New("empty url string")
	ErrEmptyURL   = errors.New("empty token string")
)
