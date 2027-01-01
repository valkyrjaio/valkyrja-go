/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package constant_test

import (
	"slices"
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

func TestGetTextReturnsTheReasonPhrase(t *testing.T) {
	t.Parallel()

	tests := map[constant.StatusCode]string{
		constant.StatusCodeContinue:             "Continue",
		constant.StatusCodeOk:                   "OK",
		constant.StatusCodeNotFound:             "Not Found",
		constant.StatusCodeContentTooLarge:      "Content Too Large",
		constant.StatusCodeImATeapot:            "I'm a teapot",
		constant.StatusCodeUnprocessableContent: "Unprocessable Content",
		constant.StatusCodeInternalServerError:  "Internal Server Error",
	}

	for code, text := range tests {
		if code.GetText() != text {
			t.Errorf("GetText for %d must be %q, but is %q", code, text, code.GetText())
		}
	}
}

func TestGetTextIsEmptyForAnUnknownStatusCode(t *testing.T) {
	t.Parallel()

	if constant.StatusCode(999).GetText() != "" {
		t.Errorf("GetText for an unknown code must be empty, but is: %q", constant.StatusCode(999).GetText())
	}
}

func TestIsValidReportsWhetherTheFrameworkKnowsTheStatusCode(t *testing.T) {
	t.Parallel()

	if !constant.StatusCodeOk.IsValid() {
		t.Error("IsValid must be true for a known status code, but is false")
	}

	if constant.StatusCode(999).IsValid() {
		t.Error("IsValid must be false for an unknown status code, but is true")
	}
}

func TestCodeReturnsTheStatusCodeAsAnInteger(t *testing.T) {
	t.Parallel()

	if constant.StatusCodeNotFound.Code() != 404 {
		t.Errorf("Code must be 404, but is %d", constant.StatusCodeNotFound.Code())
	}
}

func TestIsRedirectReportsEachRedirectStatusCode(t *testing.T) {
	t.Parallel()

	tests := map[constant.StatusCode]bool{
		constant.StatusCodeOk:                false,
		constant.StatusCodeMultipleChoices:   true,
		constant.StatusCodeFound:             true,
		constant.StatusCodePermanentRedirect: true,
		constant.StatusCodeBadRequest:        false,
	}

	for code, expected := range tests {
		if code.IsRedirect() != expected {
			t.Errorf("IsRedirect for %d must be %t, but is %t", code, expected, code.IsRedirect())
		}
	}
}

// RFC 9110 section 15: 4xx is a client error, and 5xx is a server error.
func TestErrorClassesFollowTheRanges(t *testing.T) {
	t.Parallel()

	type classes struct{ client, server bool }

	tests := map[constant.StatusCode]classes{
		constant.StatusCodeOk:                            {false, false},
		constant.StatusCodePermanentRedirect:             {false, false},
		constant.StatusCodeBadRequest:                    {true, false},
		constant.StatusCodeNotFound:                      {true, false},
		constant.StatusCodeUnavailableForLegalReasons:    {true, false},
		constant.StatusCodeInternalServerError:           {false, true},
		constant.StatusCodeServiceUnavailable:            {false, true},
		constant.StatusCodeNetworkAuthenticationRequired: {false, true},
	}

	for code, expected := range tests {
		if code.IsClientError() != expected.client {
			t.Errorf("IsClientError for %d must be %t, but is %t", code, expected.client, code.IsClientError())
		}

		if code.IsServerError() != expected.server {
			t.Errorf("IsServerError for %d must be %t, but is %t", code, expected.server, code.IsServerError())
		}

		if code.IsError() != (expected.client || expected.server) {
			t.Errorf("IsError for %d must be %t, but is %t", code, expected.client || expected.server, code.IsError())
		}
	}
}

func TestGetAllRequestMethodsLeavesOutTheAnyMethod(t *testing.T) {
	t.Parallel()

	methods := constant.GetAllRequestMethods()

	if len(methods) != 9 {
		t.Errorf("GetAllRequestMethods must return nine methods, but returned: %d", len(methods))
	}

	if slices.Contains(methods, constant.RequestMethodAny) {
		t.Error("GetAllRequestMethods must leave out the any method, but returned it")
	}

	if !slices.Contains(methods, constant.RequestMethodGet) {
		t.Error("GetAllRequestMethods must return the get method, but did not")
	}
}

func TestIsValidPortAcceptsThePortRange(t *testing.T) {
	t.Parallel()

	tests := map[int]bool{
		constant.PortMin - 1: false,
		constant.PortMin:     true,
		constant.PortHttp:    true,
		constant.PortHttps:   true,
		constant.PortMax:     true,
		constant.PortMax + 1: false,
	}

	for port, valid := range tests {
		if constant.IsValidPort(port) != valid {
			t.Errorf("IsValidPort for %d must be %t, but is %t", port, valid, constant.IsValidPort(port))
		}
	}
}

func TestIsReadableReportsEachReadableMode(t *testing.T) {
	t.Parallel()

	readable := []constant.Mode{
		constant.ModeRead,
		constant.ModeReadWrite,
		constant.ModeWriteRead,
		constant.ModeWriteReadEnd,
		constant.ModeCreateWriteRead,
		constant.ModeWriteReadCreate,
	}

	for _, mode := range readable {
		if !mode.IsReadable() {
			t.Errorf("IsReadable for %q must be true, but is false", mode)
		}
	}

	if constant.ModeWrite.IsReadable() {
		t.Error("IsReadable for the write mode must be false, but is true")
	}
}

func TestIsReadableReadsTheFlagsOfTheMode(t *testing.T) {
	t.Parallel()

	tests := map[constant.Mode]bool{
		"rb": true,
		"+":  true,
		"wb": false,
		"e":  false,
		"":   false,
	}

	for mode, expected := range tests {
		if mode.IsReadable() != expected {
			t.Errorf("IsReadable for %q must be %t, but is %t", mode, expected, mode.IsReadable())
		}
	}
}

func TestIsWritableReportsEachWritableMode(t *testing.T) {
	t.Parallel()

	writable := []constant.Mode{
		constant.ModeReadWrite,
		constant.ModeWrite,
		constant.ModeWriteRead,
		constant.ModeWriteEnd,
		constant.ModeWriteReadEnd,
		constant.ModeCreateWrite,
		constant.ModeCreateWriteRead,
		constant.ModeWriteCreate,
		constant.ModeWriteReadCreate,
	}

	for _, mode := range writable {
		if !mode.IsWritable() {
			t.Errorf("IsWritable for %q must be true, but is false", mode)
		}
	}

	if constant.ModeRead.IsWritable() {
		t.Error("IsWritable for the read mode must be false, but is true")
	}
}

func TestIsWritableReadsTheFlagsOfTheMode(t *testing.T) {
	t.Parallel()

	tests := map[constant.Mode]bool{
		"wb": true,
		"+":  true,
		"rb": false,
		"e":  false,
		"":   false,
	}

	for mode, expected := range tests {
		if mode.IsWritable() != expected {
			t.Errorf("IsWritable for %q must be %t, but is %t", mode, expected, mode.IsWritable())
		}
	}
}

func TestEachUploadErrorHoldsItsNumber(t *testing.T) {
	t.Parallel()

	tests := map[constant.UploadError]int{
		constant.UploadErrorOk:        0,
		constant.UploadErrorIniSize:   1,
		constant.UploadErrorFormSize:  2,
		constant.UploadErrorPartial:   3,
		constant.UploadErrorNoFile:    4,
		constant.UploadErrorNoTmpDir:  6,
		constant.UploadErrorCantWrite: 7,
		constant.UploadErrorExtension: 8,
	}

	for uploadError, expected := range tests {
		if int(uploadError) != expected {
			t.Errorf("expected %d, and it gave %d", expected, int(uploadError))
		}
	}
}

func TestTheContentTypeValuesCarryTheirCharset(t *testing.T) {
	t.Parallel()

	if constant.ContentTypeValueTextHtmlUtf8 != "text/html; charset=utf-8" {
		t.Errorf("the html value must carry its charset, but is: %s", constant.ContentTypeValueTextHtmlUtf8)
	}

	if constant.ContentTypeValueApplicationXmlUtf8 != "application/xml; charset=utf-8" {
		t.Errorf("the xml value must carry its charset, but is: %s", constant.ContentTypeValueApplicationXmlUtf8)
	}
}
