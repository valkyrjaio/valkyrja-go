/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type EventDataContract interface {
	// GetEvents returns each event identifier with the names of its listeners,
	// in the order that the collection recorded them.
	GetEvents() map[string][]string

	// GetListeners returns a factory for each listener, keyed by the listener's
	// name.
	GetListeners() map[string]ListenerFactory
}
