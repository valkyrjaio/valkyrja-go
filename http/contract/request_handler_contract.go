/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"net/http"
)

type RequestHandlerContract interface {
	// Handle returns the response for the request.
	Handle(request ServerRequestContract) ResponseContract

	// Send writes the response to the writer.
	Send(response ResponseContract, writer http.ResponseWriter) RequestHandlerContract

	// Terminate runs what is left after the server sent the response.
	Terminate(request ServerRequestContract, response ResponseContract)

	// Run handles the request, sends the response, and terminates.
	Run(request ServerRequestContract, writer http.ResponseWriter)
}
