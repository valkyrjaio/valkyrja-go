/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ExceptionResponseRequestHandlerContract interface {
	RequestHandlerContract

	// CreateResponseFromThrowable returns the response for the failure.
	CreateResponseFromThrowable(throwable error) ResponseContract
}
