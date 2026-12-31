/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HandlerContract interface {
	// Add appends each middleware, by binding key, after the ones the handler
	// holds.
	Add(middleware ...string)
}
