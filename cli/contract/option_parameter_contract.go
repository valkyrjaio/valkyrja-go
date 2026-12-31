/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/cli/routing/constant"
)

//nolint:interfacebloat // Parity with the PHP reference implementation.
type OptionParameterContract interface {
	ParameterContract

	// GetShortNames returns each one-letter name of the option.
	GetShortNames() []string

	// WithShortNames returns a copy of the option with other short names.
	WithShortNames(shortNames ...string) OptionParameterContract

	// WithAddedShortNames returns a copy of the option with the short names
	// appended.
	WithAddedShortNames(shortNames ...string) OptionParameterContract

	// GetMode returns whether the command needs the option.
	GetMode() constant.OptionMode

	// WithMode returns a copy of the option in another mode.
	WithMode(mode constant.OptionMode) OptionParameterContract

	// GetValueMode returns how many values the option takes.
	GetValueMode() constant.OptionValueMode

	// WithValueMode returns a copy of the option in another value mode.
	WithValueMode(valueMode constant.OptionValueMode) OptionParameterContract

	// HasValueDisplayName reports whether the help text names the value.
	HasValueDisplayName() bool

	// GetValueDisplayName returns the name that the help text gives the value.
	GetValueDisplayName() string

	// WithValueDisplayName returns a copy of the option with another display
	// name.
	WithValueDisplayName(valueName string) OptionParameterContract

	// GetValidValues returns each value that the option accepts.
	GetValidValues() []string

	// WithValidValues returns a copy of the option that accepts other values.
	WithValidValues(validValues ...string) OptionParameterContract

	// WithAddedValidValues returns a copy of the option with the valid values
	// appended.
	WithAddedValidValues(validValues ...string) OptionParameterContract

	// HasDefaultValue reports whether the option has a value that the caller
	// leaves out.
	HasDefaultValue() bool

	// GetDefaultValue returns the value that the option uses where the caller
	// gives none.
	GetDefaultValue() string

	// WithDefaultValue returns a copy of the option with another default value.
	WithDefaultValue(defaultValue string) OptionParameterContract

	// GetOptions returns each option that the caller typed for this parameter.
	GetOptions() []OptionContract

	// WithOptions returns a copy of the parameter with other options, and
	// reports a failure where an option carries a value that the parameter takes
	// no value for.
	WithOptions(options ...OptionContract) (OptionParameterContract, error)

	// WithAddedOptions returns a copy of the parameter with the options
	// appended, and reports a failure the way `WithOptions` does.
	WithAddedOptions(options ...OptionContract) (OptionParameterContract, error)
}
