package api17track

import "github.com/17track/17track-sdk-go/v2/internal/requestconfig"

// APIError is returned for non-2xx HTTP responses.
type APIError = requestconfig.APIError

type BadRequestError = requestconfig.BadRequestError
type UnauthorizedError = requestconfig.UnauthorizedError
type PermissionDeniedError = requestconfig.PermissionDeniedError
type NotFoundError = requestconfig.NotFoundError
type ConflictError = requestconfig.ConflictError
type UnprocessableEntityError = requestconfig.UnprocessableEntityError
type RateLimitedError = requestconfig.RateLimitedError
type InternalError = requestconfig.InternalError
