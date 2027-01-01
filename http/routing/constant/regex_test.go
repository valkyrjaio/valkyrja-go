/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package constant_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/http/routing/constant"
)

func TestRegexUuidRequiresAVersionAndTheVariant(t *testing.T) {
	t.Parallel()

	const uuidV2 = "78cbd961-d07b-2ef9-89a7-b4ec9d1a70f0"

	general := regexp.MustCompile("^" + constant.RegexUuid + "$")

	for version, regex := range map[string]string{
		"1": constant.RegexUuidV1,
		"3": constant.RegexUuidV3,
		"4": constant.RegexUuidV4,
		"5": constant.RegexUuidV5,
		"6": constant.RegexUuidV6,
		"7": constant.RegexUuidV7,
		"8": constant.RegexUuidV8,
	} {
		pattern := regexp.MustCompile("^" + regex + "$")

		for variant, want := range map[string]bool{
			"8": true, "9": true, "a": true, "b": true, "A": true, "B": true,
			"0": false, "7": false, "c": false, "F": false,
		} {
			value := "78cbd961-d07b-" + version + "ef9-" + variant + "9a7-b4ec9d1a70f0"

			if got := pattern.MatchString(value); got != want {
				t.Errorf("the version %s pattern matches %s = %t, want %t", version, value, got, want)
			}

			if got := general.MatchString(value); got != want {
				t.Errorf("RegexUuid matches %s = %t, want %t", value, got, want)
			}
		}

		if pattern.MatchString(uuidV2) {
			t.Errorf("the version %s pattern matches the version 2 value %s", version, uuidV2)
		}
	}

	if !general.MatchString(uuidV2) {
		t.Errorf("RegexUuid does not match %s", uuidV2)
	}
}

func TestRegexUuidRejectsAnUnknownVersion(t *testing.T) {
	t.Parallel()

	pattern := regexp.MustCompile("^" + constant.RegexUuid + "$")

	for _, version := range []string{"0", "9", "a", "F"} {
		if value := "78cbd961-d07b-" + version + "ef9-89a7-b4ec9d1a70f0"; pattern.MatchString(value) {
			t.Errorf("RegexUuid matches %s", value)
		}
	}
}

func TestRegexVlidRequiresTheLengthOfTheVersion(t *testing.T) {
	t.Parallel()

	general := regexp.MustCompile("^" + constant.RegexVlid + "$")
	lengths := map[string]int{"1": 12, "2": 16, "3": 8, "4": 4}

	for version, regex := range map[string]string{
		"1": constant.RegexVlidV1,
		"2": constant.RegexVlidV2,
		"3": constant.RegexVlidV3,
		"4": constant.RegexVlidV4,
	} {
		pattern := regexp.MustCompile("^" + regex + "$")

		for _, length := range lengths {
			value := "04YHJMN6F5XHM" + version + strings.Repeat("Z", length)
			want := length == lengths[version]

			if got := pattern.MatchString(value); got != want {
				t.Errorf("the version %s pattern matches %s = %t, want %t", version, value, got, want)
			}

			if got := general.MatchString(value); got != want {
				t.Errorf("RegexVlid matches %s = %t, want %t", value, got, want)
			}
		}
	}
}
