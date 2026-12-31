/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/cli/interaction/constant"
)

type OptionContract interface {
	// GetName returns the name of the option.
	GetName() string

	// WithName returns a copy of the option under another name.
	WithName(name string) OptionContract

	// HasValue reports whether the caller gave the option a value.
	HasValue() bool

	// GetValue returns the value of the option.
	GetValue() string

	// WithValue returns a copy of the option with another value.
	WithValue(value string) OptionContract

	// WithoutValue returns a copy of the option with no value.
	WithoutValue() OptionContract

	// GetType returns the type of the option, which says how the caller spells
	// it.
	GetType() constant.OptionType

	// WithType returns a copy of the option of another type.
	WithType(optionType constant.OptionType) OptionContract
}
