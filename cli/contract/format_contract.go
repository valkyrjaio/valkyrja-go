/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type FormatContract interface {
	// GetSetCode returns the code that starts the format.
	GetSetCode() string

	// WithSetCode returns a copy of the format for another start code.
	WithSetCode(setCode string) FormatContract

	// GetUnsetCode returns the code that ends the format.
	GetUnsetCode() string

	// WithUnsetCode returns a copy of the format for another end code.
	WithUnsetCode(unsetCode string) FormatContract
}
