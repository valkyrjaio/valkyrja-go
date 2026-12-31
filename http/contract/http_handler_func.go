/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
)

type HttpHandlerFunc func(container containercontract.ContainerContract, route RouteContract) ResponseContract
