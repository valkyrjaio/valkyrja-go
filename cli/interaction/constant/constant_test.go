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

	"github.com/valkyrjaio/valkyrja-go/v26/cli/interaction/constant"
)

func TestEachExitCodeHoldsItsSysexitsValue(t *testing.T) {
	t.Parallel()

	tests := map[constant.ExitCode]int{
		constant.ExitCodeSuccess:       0,
		constant.ExitCodeError:         1,
		constant.ExitCodeUsageError:    64,
		constant.ExitCodeDataError:     65,
		constant.ExitCodeNoInput:       66,
		constant.ExitCodeNoUser:        67,
		constant.ExitCodeUnavailable:   69,
		constant.ExitCodeSoftwareError: 70,
		constant.ExitCodeOsError:       71,
		constant.ExitCodeOsFileError:   72,
		constant.ExitCodeCantCreate:    73,
		constant.ExitCodeIoError:       74,
		constant.ExitCodeTempFail:      75,
		constant.ExitCodeProtocolError: 76,
		constant.ExitCodeNoPermission:  77,
		constant.ExitCodeConfigError:   78,
		constant.ExitCodeAutoExit:      255,
	}

	for code, value := range tests {
		if int(code) != value {
			t.Errorf("the exit code must be %d, but is %d", value, code)
		}
	}
}

func TestGetDefaultReturnsTheCodeThatEndsTheStyle(t *testing.T) {
	t.Parallel()

	tests := map[constant.Style]int{
		constant.StyleBold:       22,
		constant.StyleUnderscore: 24,
		constant.StyleBlink:      25,
		constant.StyleInverse:    27,
		constant.StyleConceal:    28,
	}

	for style, code := range tests {
		if style.GetDefault() != code {
			t.Errorf("GetDefault for %d must be %d, but is %d", style, code, style.GetDefault())
		}
	}
}

func TestGetDefaultIsZeroForAnUnknownStyle(t *testing.T) {
	t.Parallel()

	if constant.Style(99).GetDefault() != 0 {
		t.Errorf("GetDefault for an unknown style must be zero, but is: %d", constant.Style(99).GetDefault())
	}
}
