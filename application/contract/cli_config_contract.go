/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliConfigContract interface {
	ConfigContract

	// GetApplicationName returns the name that the CLI prints for itself.
	GetApplicationName() string

	// GetDefaultCommandName returns the command that runs where the caller
	// names none.
	GetDefaultCommandName() string

	// GetInputReceivedMiddleware returns the binding key of each
	// input-received middleware.
	GetInputReceivedMiddleware() []string

	// GetRouteMatchedMiddleware returns the binding key of each route-matched
	// middleware.
	GetRouteMatchedMiddleware() []string

	// GetRouteNotMatchedMiddleware returns the binding key of each
	// route-not-matched middleware.
	GetRouteNotMatchedMiddleware() []string

	// GetRouteDispatchedMiddleware returns the binding key of each
	// route-dispatched middleware.
	GetRouteDispatchedMiddleware() []string

	// GetThrowableCaughtMiddleware returns the binding key of each
	// throwable-caught middleware.
	GetThrowableCaughtMiddleware() []string

	// GetProcessExitingMiddleware returns the binding key of each
	// process-exiting middleware.
	GetProcessExitingMiddleware() []string
}
