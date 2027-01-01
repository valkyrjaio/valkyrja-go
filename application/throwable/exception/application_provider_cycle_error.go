/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package exception

import (
	"fmt"
	"strings"

	throwableexception "github.com/valkyrjaio/valkyrja-go/v26/throwable/exception"
)

type ApplicationProviderCycleError struct {
	ApplicationInvalidArgumentError
}

// NewApplicationProviderCycleError builds the error for the names of the
// providers on a path, which ends with the provider that names itself.
func NewApplicationProviderCycleError(path []string) *ApplicationProviderCycleError {
	return &ApplicationProviderCycleError{
		ApplicationInvalidArgumentError: ApplicationInvalidArgumentError{
			ValkyrjaInvalidArgumentError: throwableexception.NewValkyrjaInvalidArgumentError(
				fmt.Sprintf(
					"Component provider `%s` names itself through its dependencies: %s.",
					path[len(path)-1],
					strings.Join(path, " -> "),
				),
				nil,
			),
		},
	}
}
