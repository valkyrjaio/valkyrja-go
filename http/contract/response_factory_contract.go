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

type ResponseFactoryContract interface {
	// CreateResponse builds a response that carries the content.
	CreateResponse(
		content string,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) ResponseContract

	// CreateTextResponse builds a response that carries plain text.
	CreateTextResponse(
		content string,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) TextResponseContract

	// CreateJsonResponse builds a response that carries the data as JSON.
	CreateJsonResponse(
		data map[string]any,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) JsonResponseContract

	// CreateJsonpResponse builds a response that wraps the JSON in the
	// callback.
	CreateJsonpResponse(
		callback string,
		data map[string]any,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) JsonResponseContract

	// CreateRedirectResponse builds a response that sends the client to the
	// URI.
	CreateRedirectResponse(
		uri string,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) RedirectResponseContract
}
