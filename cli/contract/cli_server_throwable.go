/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliServerThrowable interface {
	CliThrowable

	// IsCliServerThrowable marks the error as one that the CLI server raised.
	IsCliServerThrowable() bool
}
