/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouterContract interface {
	// Dispatch matches the input to a command and runs it.
	Dispatch(input InputContract) OutputContract

	// DispatchRoute runs the command for the input.
	DispatchRoute(input InputContract, route RouteContract) OutputContract
}
