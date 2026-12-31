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

type JsonResponseContract interface {
	ResponseContract

	// CreateFromData returns a response that carries the data as JSON.
	CreateFromData(
		data map[string]any,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) JsonResponseContract

	// GetBodyAsJson returns the body of the response as parsed JSON.
	GetBodyAsJson() map[string]any

	// WithJsonAsBody returns a copy of the response that carries the data as
	// JSON.
	WithJsonAsBody(data map[string]any) JsonResponseContract

	// WithCallback returns a copy of the response that wraps the JSON in a
	// callback, which makes it JSONP.
	WithCallback(callback string) JsonResponseContract

	// WithoutCallback returns a copy of the response with no callback.
	WithoutCallback() JsonResponseContract
}
