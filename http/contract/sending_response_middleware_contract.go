/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type SendingResponseMiddlewareContract interface {
	// SendingResponse runs the middleware.
	SendingResponse(
		request ServerRequestContract,
		response ResponseContract,
		handler SendingResponseHandlerContract,
	) ResponseContract
}
