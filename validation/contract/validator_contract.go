/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ValidatorContract interface {
	// ValidateRules reports whether every subject passes every rule of its
	// own.
	ValidateRules() bool

	// SetRules replaces the rules, keyed by the name of the subject that each
	// set applies to.
	SetRules(rules map[string][]RuleContract)

	// GetErrorMessages returns one message for each subject that failed.
	GetErrorMessages() map[string]string

	// HasFirstErrorMessage reports whether a subject failed.
	HasFirstErrorMessage() bool

	// GetFirstErrorMessage returns the message of the first subject that
	// failed.
	GetFirstErrorMessage() string
}
