/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type LogStreamConfigContract interface {
	// GetStreamFilePath returns the file that the logger writes to, and an
	// empty string where it writes to the standard error of the process.
	GetStreamFilePath() string
}
