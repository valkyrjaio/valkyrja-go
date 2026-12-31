/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package contract holds every contract of the application component.
//
// The package sits above the other components' contract packages and imports
// them. That is why the Go port builds the contract layer of every component
// before it builds the application: `ApplicationContract` names the CLI and the
// HTTP route provider contracts, and Go resolves an import at package level, so
// those packages must compile first. The other ports have no such constraint,
// because a type-only import may be circular in TypeScript and in PHP.
package contract
