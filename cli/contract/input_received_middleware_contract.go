/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type InputReceivedMiddlewareContract interface {
	// InputReceived runs the middleware.
	InputReceived(input InputContract, handler InputReceivedHandlerContract) InputReceivedResultContract
}
