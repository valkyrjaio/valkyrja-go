/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ArgumentsCapableEventContract interface {
	EventContract

	// WithArguments returns a copy of the event that holds the arguments.
	WithArguments(arguments []any) EventContract
}
