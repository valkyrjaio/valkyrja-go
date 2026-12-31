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

type ArgumentParameterContract interface {
	ParameterContract

	// GetMode returns whether the command needs the argument.
	GetMode() constant.ArgumentMode

	// WithMode returns a copy of the argument in another mode.
	WithMode(mode constant.ArgumentMode) ArgumentParameterContract

	// GetValueMode returns how many values the argument takes.
	GetValueMode() constant.ArgumentValueMode

	// WithValueMode returns a copy of the argument in another value mode.
	WithValueMode(valueMode constant.ArgumentValueMode) ArgumentParameterContract

	// GetArguments returns each argument that the caller typed for this
	// parameter.
	GetArguments() []ArgumentContract

	// WithArguments returns a copy of the parameter with other arguments.
	WithArguments(arguments ...ArgumentContract) ArgumentParameterContract

	// WithAddedArguments returns a copy of the parameter with the arguments
	// appended.
	WithAddedArguments(arguments ...ArgumentContract) ArgumentParameterContract
}
