/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RequestReceivedHandlerContract interface {
	HandlerContract

	// RequestReceived runs each middleware that the handler holds.
	RequestReceived(request ServerRequestContract) RequestReceivedResultContract
}
