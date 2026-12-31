/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliInteractionThrowable interface {
	CliThrowable

	// IsCliInteractionThrowable marks the error as one that the CLI interaction sub-component raised.
	IsCliInteractionThrowable() bool
}
