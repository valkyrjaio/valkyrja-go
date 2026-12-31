/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ComponentContract interface {
	// GetToken returns the token of the component.
	GetToken() string

	// WithToken returns a copy of the component for another token.
	WithToken(token string) ComponentContract

	// GetText returns the text of the component.
	GetText() string

	// WithText returns a copy of the component for another text.
	WithText(text string) ComponentContract

	// String returns the whole component as a string.
	String() string
}
