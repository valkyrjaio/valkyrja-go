/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RuleContract interface {
	// GetSubject returns what the rule validates.
	GetSubject() any

	// IsValid reports whether the subject passes the rule.
	IsValid() bool

	// Validate runs the rule. It reports a failure where the subject fails it.
	//
	// The other ports throw here. Go reports a failure with a returned error,
	// which the method naming rules require.
	Validate() error
}
