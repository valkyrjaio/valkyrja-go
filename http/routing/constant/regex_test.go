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
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/http/routing/constant"
)

func TestRegexUuidV4RequiresItsVersionAndVariant(t *testing.T) {
	t.Parallel()

	pattern := regexp.MustCompile("^" + constant.RegexUuidV4 + "$")

	for value, want := range map[string]bool{
		"78cbd961-d07b-4ef9-89a7-b4ec9d1a70f0": true,
		"78cbd961-d07b-4ef9-99a7-b4ec9d1a70f0": true,
		"78cbd961-d07b-4ef9-a9a7-b4ec9d1a70f0": true,
		"78cbd961-d07b-4ef9-b9a7-b4ec9d1a70f0": true,
		"78CBD961-D07B-4EF9-A9A7-B4EC9D1A70F0": true,
		"78CBD961-D07B-4EF9-B9A7-B4EC9D1A70F0": true,
		"78cbd961-d07b-4ef9-09a7-b4ec9d1a70f0": false,
		"78cbd961-d07b-4ef9-79a7-b4ec9d1a70f0": false,
		"78cbd961-d07b-4ef9-c9a7-b4ec9d1a70f0": false,
		"78CBD961-D07B-4EF9-F9A7-B4EC9D1A70F0": false,
		"78cbd961-d07b-7ef9-89a7-b4ec9d1a70f0": false,
	} {
		if got := pattern.MatchString(value); got != want {
			t.Errorf("RegexUuidV4 matches %s = %t, want %t", value, got, want)
		}
	}
}
