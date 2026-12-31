/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type FormatterContract interface {
	// GetFormats returns each format that the formatter applies.
	GetFormats() []FormatContract

	// WithFormats returns a copy of the formatter with other formats.
	WithFormats(formats ...FormatContract) FormatterContract

	// FormatText returns the text, wrapped in each format.
	FormatText(text string) string
}
