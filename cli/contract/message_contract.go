/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type MessageContract interface {
	// GetText returns the text of the message.
	GetText() string

	// GetFormattedText returns the text with the formatter applied.
	GetFormattedText() string

	// WithText returns a copy of the message with another text.
	WithText(text string) MessageContract

	// HasFormatter reports whether the message carries a formatter.
	HasFormatter() bool

	// GetFormatter returns the formatter of the message.
	GetFormatter() FormatterContract

	// WithFormatter returns a copy of the message with another formatter.
	WithFormatter(formatter FormatterContract) MessageContract

	// WithoutFormatter returns a copy of the message with no formatter.
	WithoutFormatter() MessageContract
}
