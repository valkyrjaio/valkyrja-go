/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type DispatchCollectableEventContract interface {
	EventContract

	// AddDispatch records what one listener returned.
	AddDispatch(dispatch any)

	// GetDispatches returns what each listener returned, in the order that the
	// dispatcher ran them.
	GetDispatches() []any
}
