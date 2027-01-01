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
	// code path that raised it. Two errors of one type from the same code path
	// share a trace code, so an application can count them.
	GetTraceCode() string
}
