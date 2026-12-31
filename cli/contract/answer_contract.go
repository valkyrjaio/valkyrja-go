/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type AnswerContract interface {
	MessageContract

	// GetDefaultResponse returns the response that the answer uses where the
	// caller gives none.
	GetDefaultResponse() string

	// WithDefaultResponse returns a copy of the answer with another default
	// response.
	WithDefaultResponse(defaultResponse string) AnswerContract

	// GetAllowedResponses returns each response that the answer accepts.
	GetAllowedResponses() []string

	// WithAllowedResponses returns a copy of the answer that accepts other
	// responses.
	WithAllowedResponses(allowedResponses ...string) AnswerContract

	// GetUserResponse returns what the caller typed.
	GetUserResponse() string

	// WithUserResponse returns a copy of the answer with another response from
	// the caller.
	WithUserResponse(userResponse string) AnswerContract

	// HasValidationCallable reports whether the answer validates a response
	// with a callable.
	HasValidationCallable() bool

	// GetValidationCallable returns what the answer validates a response with.
	GetValidationCallable() AnswerValidationFunc

	// WithValidationCallable returns a copy of the answer that validates with
	// another callable.
	WithValidationCallable(validationCallable AnswerValidationFunc) AnswerContract

	// WithoutValidationCallable returns a copy of the answer that validates
	// with no callable.
	WithoutValidationCallable() AnswerContract

	// HasBeenAnswered reports whether the caller answered already.
	HasBeenAnswered() bool

	// WithHasBeenAnswered returns a copy of the answer with another answered
	// flag.
	WithHasBeenAnswered(hasBeenAnswered bool) AnswerContract

	// IsValidResponse reports whether what the caller typed is a response that
	// the answer accepts.
	IsValidResponse() bool
}
