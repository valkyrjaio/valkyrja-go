/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ProgressContract interface {
	MessageContract

	// IsComplete reports whether the command finished.
	IsComplete() bool

	// WithIsComplete returns a copy of the progress with another complete
	// flag.
	WithIsComplete(isComplete bool) ProgressContract

	// GetPercentage returns how far the command has come, from 0 to 100.
	GetPercentage() int

	// WithPercentage returns a copy of the progress at another percentage.
	WithPercentage(percentage int) ProgressContract
}
