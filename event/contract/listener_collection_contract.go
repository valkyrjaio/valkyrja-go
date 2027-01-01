/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type ListenerCollectionContract interface {
	// GetData returns the collection's state.
	GetData() EventDataContract

	// SetFromData replaces the collection's state.
	SetFromData(data EventDataContract)

	// HasListener reports whether the collection holds the listener.
	HasListener(listener ListenerContract) bool

	// HasListenerByID reports whether the collection holds a listener under the
	// name.
	HasListenerByID(listenerID string) bool

	// AddListener files the listener under its own name, for its own event.
	AddListener(listener ListenerContract)

	// RemoveListener removes the listener from its own event.
	RemoveListener(listener ListenerContract)

	// RemoveListenerByID removes the listener from every event.
	RemoveListenerByID(listenerID string)

	// HasListenersForEvent reports whether the collection holds a listener for
	// the event.
	HasListenersForEvent(event EventContract) bool

	// HasListenersForEventByID reports whether the collection holds a listener
	// for the event identifier.
	HasListenersForEventByID(eventID string) bool

	// GetListenersForEvent returns each listener for the event, in the order
	// that the collection recorded them.
	GetListenersForEvent(event EventContract) []ListenerContract

	// GetListenersForEventByID returns each listener for the event identifier,
	// in the order that the collection recorded them.
	GetListenersForEventByID(eventID string) []ListenerContract

	// SetListenersForEvent replaces every listener for the event with the given
	// listeners.
	SetListenersForEvent(event EventContract, listeners ...ListenerContract)

	// SetListenersForEventByID replaces every listener for the event identifier
	// with the given listeners.
	SetListenersForEventByID(eventID string, listeners ...ListenerContract)

	// RemoveListenersForEvent removes every listener for the event.
	RemoveListenersForEvent(event EventContract)

	// RemoveListenersForEventByID removes every listener for the event
	// identifier.
	RemoveListenersForEventByID(eventID string)

	// GetListeners returns every listener that the collection holds.
	GetListeners() []ListenerContract

	// GetEvents returns the identifier of each event that has a listener.
	GetEvents() []string

	// GetEventsWithListeners returns each event identifier with its listeners.
	GetEventsWithListeners() map[string][]ListenerContract
}
