/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ProcessExitingMiddlewareContract interface {
	// ProcessExiting runs the middleware.
	ProcessExiting(input InputContract, output OutputContract, handler ProcessExitingHandlerContract)
}
