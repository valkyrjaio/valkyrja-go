/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type ConfigContract interface {
	// GetNamespace returns the namespace of the application.
	GetNamespace() string

	// GetDir returns the directory that the application runs from.
	GetDir() string

	// GetVersion returns the version of the application.
	GetVersion() string

	// GetEnvironment returns the environment that the application runs in.
	GetEnvironment() string

	// GetDebugMode reports whether the application runs in debug mode.
	GetDebugMode() bool

	// GetTimezone returns the timezone that the application runs in.
	GetTimezone() string

	// GetKey returns the secret key of the application.
	GetKey() string

	// GetDataPath returns the path that `sindri` writes the generated data to.
	GetDataPath() string

	// GetDataNamespace returns the namespace that `sindri` writes the generated
	// data under.
	GetDataNamespace() string

	// GetProviders returns each component provider that the application
	// registers.
	GetProviders() []ComponentProviderContract

	// GetCallbacks returns each callback that runs once the application
	// publishes its providers.
	GetCallbacks() []ApplicationCallbackFunc
}
