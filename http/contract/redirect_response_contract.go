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

type RedirectResponseContract interface {
	ResponseContract

	// CreateFromUri returns a response that sends the client to the URI.
	CreateFromUri(
		uri UriContract,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) RedirectResponseContract

	// GetUri returns the URI that the response sends the client to.
	GetUri() UriContract

	// WithUri returns a copy of the response for another URI.
	WithUri(uri UriContract) RedirectResponseContract

	// Secure returns a copy of the response that sends the client to the path
	// over HTTPS.
	Secure(path string, request ServerRequestContract) RedirectResponseContract

	// Back returns a copy of the response that sends the client to the URI that
	// it came from.
	Back(request ServerRequestContract) RedirectResponseContract
}
