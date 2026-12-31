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

type RequestContract interface {
	MessageContract

	// GetRequestTarget returns the target of the request.
	GetRequestTarget() string

	// WithRequestTarget returns a copy of the request for another target.
	WithRequestTarget(requestTarget string) RequestContract

	// GetMethod returns the request method.
	GetMethod() constant.RequestMethod

	// WithMethod returns a copy of the request for another method.
	WithMethod(method constant.RequestMethod) RequestContract

	// GetUri returns the URI of the request.
	GetUri() UriContract

	// WithUri returns a copy of the request for another URI. It keeps the host
	// header where preserveHost is true.
	WithUri(uri UriContract, preserveHost bool) RequestContract
}
