/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type StoppableEventContract interface {
	EventContract

	// IsPropagationStopped reports whether the dispatcher stops before it runs
	// the next listener.
	IsPropagationStopped() bool
}
