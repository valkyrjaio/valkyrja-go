/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type InputContract interface {
	// GetCaller returns the path that the caller ran.
	GetCaller() string

	// WithCaller returns a copy of the input for another caller.
	WithCaller(caller string) InputContract

	// GetCommandName returns the name of the command that the caller ran.
	GetCommandName() string

	// WithCommandName returns a copy of the input for another command.
	WithCommandName(commandName string) InputContract

	// GetArguments returns each positional argument, in the order that the
	// caller typed them.
	GetArguments() []ArgumentContract

	// WithArguments returns a copy of the input with other arguments.
	WithArguments(arguments ...ArgumentContract) InputContract

	// WithAddedArgument returns a copy of the input with the argument appended.
	WithAddedArgument(argument ArgumentContract) InputContract

	// WithoutArgument returns a copy of the input without the argument that
	// carries the value.
	WithoutArgument(value string) InputContract

	// WithoutArguments returns a copy of the input with no argument.
	WithoutArguments() InputContract

	// GetOptions returns each option that the caller typed.
	GetOptions() []OptionContract

	// GetOption returns each option under the name. A caller repeats an option,
	// so the result is a list.
	GetOption(name string) []OptionContract

	// HasOption reports whether the caller typed the option.
	HasOption(name string) bool

	// WithOptions returns a copy of the input with other options.
	WithOptions(options ...OptionContract) InputContract

	// WithAddedOption returns a copy of the input with the option appended.
	WithAddedOption(option OptionContract) InputContract

	// WithoutOption returns a copy of the input without the option.
	WithoutOption(name string) InputContract

	// WithoutOptions returns a copy of the input with no option.
	WithoutOptions() InputContract
}
