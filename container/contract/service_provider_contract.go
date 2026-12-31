/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ServiceProviderContract interface {
	// Publishers returns each publisher, keyed by the binding key that it
	// publishes.
	Publishers() map[string]PublishFunc
}
