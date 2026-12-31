/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type RouteContract interface {
	// GetName returns the name of the command.
	GetName() string

	// WithName returns a copy of the route under another name.
	WithName(name string) RouteContract

	// GetDescription returns the description that the help text prints.
	GetDescription() string

	// WithDescription returns a copy of the route with another description.
	WithDescription(description string) RouteContract

	// HasHelpText reports whether the route builds its own help text.
	HasHelpText() bool

	// GetHelpText returns what builds the help text.
	GetHelpText() HelpTextFunc

	// GetHelpTextMessage returns the help text as a message.
	GetHelpTextMessage() MessageContract

	// WithHelpText returns a copy of the route that builds another help text.
	WithHelpText(helpText HelpTextFunc) RouteContract

	// HasArguments reports whether the command takes an argument.
	HasArguments() bool

	// GetArguments returns each argument of the command.
	GetArguments() []ArgumentParameterContract

	// HasArgument reports whether the command takes the argument.
	HasArgument(name string) bool

	// GetArgument returns the argument under the name.
	GetArgument(name string) ArgumentParameterContract

	// HasProvidedArgument reports whether the caller gave an argument that the
	// route declares.
	HasProvidedArgument(name string) bool

	// GetArgumentValue returns the first value the caller gave an argument, and
	// the default where that value is empty.
	GetArgumentValue(name string, defaultValue string) string

	// WithArguments returns a copy of the route with other arguments.
	WithArguments(arguments ...ArgumentParameterContract) RouteContract

	// WithAddedArguments returns a copy of the route with the arguments
	// appended.
	WithAddedArguments(arguments ...ArgumentParameterContract) RouteContract

	// HasOptions reports whether the command takes an option.
	HasOptions() bool

	// GetOptions returns each option of the command.
	GetOptions() []OptionParameterContract

	// HasOption reports whether the command takes the option.
	HasOption(name string) bool

	// GetOption returns the option under the name.
	GetOption(name string) OptionParameterContract

	// HasProvidedOption reports whether the caller gave an option that the
	// route declares.
	HasProvidedOption(name string) bool

	// GetOptionValue returns the first value the caller gave an option. It
	// returns the default where the call gives one, then the option's own
	// declared default value, and then an empty string.
	GetOptionValue(name string, defaultValue *string) string

	// WithOptions returns a copy of the route with other options.
	WithOptions(options ...OptionParameterContract) RouteContract

	// WithAddedOptions returns a copy of the route with the options appended.
	WithAddedOptions(options ...OptionParameterContract) RouteContract

	// GetRouteMatchedMiddleware returns the binding key of each route-matched
	// middleware.
	GetRouteMatchedMiddleware() []string

	// WithRouteMatchedMiddleware returns a copy of the route with other
	// route-matched middleware.
	WithRouteMatchedMiddleware(middleware ...string) RouteContract

	// WithAddedRouteMatchedMiddleware returns a copy of the route with the
	// route-matched middleware appended.
	WithAddedRouteMatchedMiddleware(middleware ...string) RouteContract

	// GetRouteDispatchedMiddleware returns the binding key of each
	// route-dispatched middleware.
	GetRouteDispatchedMiddleware() []string

	// WithRouteDispatchedMiddleware returns a copy of the route with other
	// route-dispatched middleware.
	WithRouteDispatchedMiddleware(middleware ...string) RouteContract

	// WithAddedRouteDispatchedMiddleware returns a copy of the route with the
	// route-dispatched middleware appended.
	WithAddedRouteDispatchedMiddleware(middleware ...string) RouteContract

	// GetThrowableCaughtMiddleware returns the binding key of each
	// throwable-caught middleware.
	GetThrowableCaughtMiddleware() []string

	// WithThrowableCaughtMiddleware returns a copy of the route with other
	// throwable-caught middleware.
	WithThrowableCaughtMiddleware(middleware ...string) RouteContract

	// WithAddedThrowableCaughtMiddleware returns a copy of the route with the
	// throwable-caught middleware appended.
	WithAddedThrowableCaughtMiddleware(middleware ...string) RouteContract

	// GetProcessExitingMiddleware returns the binding key of each
	// process-exiting middleware.
	GetProcessExitingMiddleware() []string

	// WithProcessExitingMiddleware returns a copy of the route with other
	// process-exiting middleware.
	WithProcessExitingMiddleware(middleware ...string) RouteContract

	// WithAddedProcessExitingMiddleware returns a copy of the route with the
	// process-exiting middleware appended.
	WithAddedProcessExitingMiddleware(middleware ...string) RouteContract

	// GetHandler returns what the command runs.
	GetHandler() CliHandlerFunc

	// WithHandler returns a copy of the route that runs another handler.
	WithHandler(handler CliHandlerFunc) RouteContract
}
