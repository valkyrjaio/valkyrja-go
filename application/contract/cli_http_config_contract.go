/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliHttpConfigContract interface {
	// GetHttpConfig returns the HTTP config that the CLI boots the HTTP
	// application with.
	GetHttpConfig() HttpConfigContract
}
