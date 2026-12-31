/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

type ResponseContract interface {
	MessageContract

	// Create returns a response with the content, the status code, and the
	// headers.
	Create(content string, statusCode constant.StatusCode, headers HeaderCollectionContract) ResponseContract

	// GetStatusCode returns the status code of the response.
	GetStatusCode() constant.StatusCode

	// WithStatusCode returns a copy of the response for another status code.
	WithStatusCode(code constant.StatusCode) ResponseContract

	// GetReasonPhrase returns the reason phrase of the response.
	GetReasonPhrase() string

	// WithReasonPhrase returns a copy of the response for another reason
	// phrase.
	WithReasonPhrase(reasonPhrase string) ResponseContract

	// WithCookie returns a copy of the response that sets the cookie.
	WithCookie(cookie CookieContract) ResponseContract

	// WithoutCookie returns a copy of the response that removes the cookie.
	WithoutCookie(cookie CookieContract) ResponseContract
}
