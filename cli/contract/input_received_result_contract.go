/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type InputReceivedResultContract interface {
	// GetInput returns the input that the next middleware receives.
	GetInput() InputContract

	// GetOutput returns the output that ends the run, and nil where the run
	// continues.
	GetOutput() OutputContract

	// IsOutput reports whether the result ends the run with an output.
	IsOutput() bool
}
