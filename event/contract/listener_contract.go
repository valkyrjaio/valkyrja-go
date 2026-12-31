/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ListenerContract interface {
	// GetEventID returns the identifier of the event that the listener listens
	// for.
	GetEventID() string

	// WithEventID returns a copy of the listener for another event.
	WithEventID(eventID string) ListenerContract

	// GetName returns the unique name of the listener. The collection files the
	// listener under this name.
	GetName() string

	// WithName returns a copy of the listener under another name.
	WithName(name string) ListenerContract

	// GetHandler returns what the listener runs.
	GetHandler() ListenerHandlerFunc

	// WithHandler returns a copy of the listener that runs another handler.
	WithHandler(handler ListenerHandlerFunc) ListenerContract
}
