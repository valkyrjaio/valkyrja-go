/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package constant_test

import (
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/validation/constant"
)

func TestErrorMessageHoldsTheShippedText(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		expected string
		actual   string
	}{
		"Required":         {"This field is required.", constant.ErrorMessageRequired},
		"IntGreaterThan":   {"This field value is too low.", constant.ErrorMessageIntGreaterThan},
		"IntLessThan":      {"This field value is too high.", constant.ErrorMessageIntLessThan},
		"IsEmail":          {"This field must be a valid email.", constant.ErrorMessageIsEmail},
		"IsEqual":          {"This field must be the same.", constant.ErrorMessageIsEqual},
		"IsBool":           {"This field must be a boolean.", constant.ErrorMessageIsBool},
		"IsEmpty":          {"This field must be empty.", constant.ErrorMessageIsEmpty},
		"IsNumeric":        {"This field must be numeric.", constant.ErrorMessageIsNumeric},
		"IsString":         {"This field must be a string.", constant.ErrorMessageIsString},
		"IsNotEmpty":       {"This field must not be empty.", constant.ErrorMessageIsNotEmpty},
		"IsNotEqual":       {"This field must not be the same.", constant.ErrorMessageIsNotEqual},
		"EntityExists":     {"This field must match an existing entity.", constant.ErrorMessageEntityExists},
		"EntityNotExists":  {"This field must not match an existing entity.", constant.ErrorMessageEntityNotExists},
		"StringAlpha":      {"This field must contain only letters.", constant.ErrorMessageStringAlpha},
		"StringContains":   {"This field must contain another string.", constant.ErrorMessageStringContains},
		"StringEndsWith":   {"This field must end with another string.", constant.ErrorMessageStringEndsWith},
		"StringLowercase":  {"This field must be lowercase.", constant.ErrorMessageStringLowercase},
		"StringMax":        {"This field is too long.", constant.ErrorMessageStringMax},
		"StringMin":        {"This field is too short.", constant.ErrorMessageStringMin},
		"StringRegex":      {"This field must match the regex.", constant.ErrorMessageStringRegex},
		"StringStartsWith": {"This field must start with another string.", constant.ErrorMessageStringStartsWith},
		"StringUppercase":  {"This field must be uppercase.", constant.ErrorMessageStringUppercase},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if test.actual != test.expected {
				t.Errorf("got %q, want %q", test.actual, test.expected)
			}
		})
	}
}
