/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type WriterContract interface {
	// ShouldWriteMessage reports whether this writer writes the message.
	ShouldWriteMessage(message MessageContract) bool

	// Write writes the message, and reports a failure where the destination
	// does not take the whole message.
	Write(output OutputContract, message MessageContract) (OutputContract, error)
}
