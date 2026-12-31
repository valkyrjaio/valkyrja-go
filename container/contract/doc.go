/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package contract holds every contract of the container component.
//
// The other ports put each contract next to the type that implements it, which
// gives `Manager/Contract` and `Provider/Contract`. Go resolves an import cycle
// at the package level, and `ContainerContract` and `ServiceProviderContract`
// name each other, so a package for each one cannot compile. One `contract`
// package per component is therefore the Go spelling of the same taxonomy.
package contract
