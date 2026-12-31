/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ResponseSentHandlerContract interface {
	HandlerContract

	// ResponseSent runs each middleware that the handler holds.
	ResponseSent(request ServerRequestContract, response ResponseContract)
}
