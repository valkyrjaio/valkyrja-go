/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type EventDispatcherContract interface {
	// Dispatch runs each listener for the event and returns the event.
	Dispatch(event EventContract) EventContract

	// DispatchIfHasListeners runs each listener for the event where the event
	// has one, and returns the event either way.
	DispatchIfHasListeners(event EventContract) EventContract

	// DispatchByID builds the event from the container and dispatches it. It
	// reports a failure where the container resolves no event for the
	// identifier.
	DispatchByID(eventID string, arguments []any) (EventContract, error)

	// DispatchByIDIfHasListeners builds the event from the container and
	// dispatches it where the event has a listener.
	DispatchByIDIfHasListeners(eventID string, arguments []any) (EventContract, error)

	// DispatchListeners runs each listener that it receives, and stops early
	// where a stoppable event stops the propagation.
	DispatchListeners(event EventContract, listeners ...ListenerContract) EventContract

	// DispatchListener runs one listener and records what it returned on an
	// event that collects it.
	DispatchListener(event EventContract, listener ListenerContract) EventContract
}
