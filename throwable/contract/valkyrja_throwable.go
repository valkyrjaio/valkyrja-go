/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ValkyrjaThrowable interface {
	error

	// GetTraceCode returns a stable identifier for the type of the error and the
	// site that raised it. Two errors of one type raised at the same site share
	// a trace code, and a reader quotes the code to locate the site.
	GetTraceCode() string
}
