/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package contract holds every contract of the HTTP component.
//
// The component keeps one `contract` package, as the container component does.
//
// Each `With` method returns a copy and leaves the receiver unchanged. The other
// ports return `this` or `static`; Go has no such return type, so each one
// returns the contract.
package contract
