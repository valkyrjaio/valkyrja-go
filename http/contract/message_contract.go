/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

type MessageContract interface {
	// GetProtocolVersion returns the HTTP protocol version of the message.
	GetProtocolVersion() constant.ProtocolVersion

	// WithProtocolVersion returns a copy of the message for another protocol
	// version.
	WithProtocolVersion(version constant.ProtocolVersion) MessageContract

	// GetHeaders returns the headers of the message.
	GetHeaders() HeaderCollectionContract

	// WithHeaders returns a copy of the message with other headers.
	WithHeaders(headers HeaderCollectionContract) MessageContract

	// GetBody returns the body of the message.
	GetBody() StreamContract

	// WithBody returns a copy of the message with another body.
	WithBody(body StreamContract) MessageContract
}
