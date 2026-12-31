/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliInteractionConfigContract interface {
	// IsQuiet reports whether an output writes less.
	IsQuiet() bool

	// IsInteractive reports whether an output asks the caller a question.
	IsInteractive() bool

	// IsSilent reports whether an output writes nothing.
	IsSilent() bool
}
