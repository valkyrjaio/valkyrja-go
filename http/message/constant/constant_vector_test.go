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

	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
	"github.com/valkyrjaio/valkyrja-go/v26/vector/fixtures"
)

func TestContentTypeValueVectors(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"APPLICATION_JSON":       constant.ContentTypeValueApplicationJson,
		"APPLICATION_JAVASCRIPT": constant.ContentTypeValueApplicationJavascript,
		"APPLICATION_XML":        constant.ContentTypeValueApplicationXml,
		"APPLICATION_XML_UTF8":   constant.ContentTypeValueApplicationXmlUtf8,
		"APPLICATION_X_WWW_FORM": constant.ContentTypeValueApplicationXWwwForm,
		"MULTIPART_FORM_DATA":    constant.ContentTypeValueMultipartFormData,
		"TEXT_HTML":              constant.ContentTypeValueTextHtml,
		"TEXT_HTML_UTF8":         constant.ContentTypeValueTextHtmlUtf8,
		"TEXT_JAVASCRIPT":        constant.ContentTypeValueTextJavascript,
		"TEXT_PLAIN":             constant.ContentTypeValueTextPlain,
		"TEXT_PLAIN_UTF8":        constant.ContentTypeValueTextPlainUtf8,
	}

	fixtures.RunVectors(t, "http.message.constant.content-type-value.value", func(input any) (any, error) {
		return fixtures.VectorLookup(values, input), nil
	})
}

func TestHeaderNameVectors(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"ACCEPT":              constant.HeaderNameAccept,
		"ACCEPT_CHARSET":      constant.HeaderNameAcceptCharset,
		"ACCEPT_ENCODING":     constant.HeaderNameAcceptEncoding,
		"ACCEPT_LANGUAGE":     constant.HeaderNameAcceptLanguage,
		"ACCEPT_RANGES":       constant.HeaderNameAcceptRanges,
		"AGE":                 constant.HeaderNameAge,
		"ALLOW":               constant.HeaderNameAllow,
		"AUTHORIZATION":       constant.HeaderNameAuthorization,
		"CACHE_CONTROL":       constant.HeaderNameCacheControl,
		"CONNECTION":          constant.HeaderNameConnection,
		"CONTENT_ENCODING":    constant.HeaderNameContentEncoding,
		"CONTENT_LANGUAGE":    constant.HeaderNameContentLanguage,
		"CONTENT_LENGTH":      constant.HeaderNameContentLength,
		"CONTENT_LOCATION":    constant.HeaderNameContentLocation,
		"CONTENT_MD5":         constant.HeaderNameContentMd5,
		"CONTENT_RANGE":       constant.HeaderNameContentRange,
		"CONTENT_TYPE":        constant.HeaderNameContentType,
		"DATE":                constant.HeaderNameDate,
		"EXPECT":              constant.HeaderNameExpect,
		"EXPIRES":             constant.HeaderNameExpires,
		"E_TAG":               constant.HeaderNameETag,
		"FROM":                constant.HeaderNameFrom,
		"HOST":                constant.HeaderNameHost,
		"IF_MATCH":            constant.HeaderNameIfMatch,
		"IF_MODIFIED_SINCE":   constant.HeaderNameIfModifiedSince,
		"IF_NONE_MATCH":       constant.HeaderNameIfNoneMatch,
		"IF_RANGE":            constant.HeaderNameIfRange,
		"IF_UNMODIFIED_SINCE": constant.HeaderNameIfUnmodifiedSince,
		"LAST_MODIFIED":       constant.HeaderNameLastModified,
		"LOCATION":            constant.HeaderNameLocation,
		"MAX_FORWARDS":        constant.HeaderNameMaxForwards,
		"PRAGMA":              constant.HeaderNamePragma,
		"PROXY_AUTHENTICATE":  constant.HeaderNameProxyAuthenticate,
		"PROXY_AUTHORIZATION": constant.HeaderNameProxyAuthorization,
		"RANGE":               constant.HeaderNameRange,
		"REFERER":             constant.HeaderNameReferer,
		"RETRY_AFTER":         constant.HeaderNameRetryAfter,
		"SERVER":              constant.HeaderNameServer,
		"SET_COOKIE":          constant.HeaderNameSetCookie,
		"TE":                  constant.HeaderNameTe,
		"TRAILER":             constant.HeaderNameTrailer,
		"TRANSFER_ENCODING":   constant.HeaderNameTransferEncoding,
		"UPGRADE":             constant.HeaderNameUpgrade,
		"USER_AGENT":          constant.HeaderNameUserAgent,
		"VARY":                constant.HeaderNameVary,
		"VIA":                 constant.HeaderNameVia,
		"WARNING":             constant.HeaderNameWarning,
		"WWW_AUTHENTICATE":    constant.HeaderNameWwwAuthenticate,
		"X_REQUESTED_WITH":    constant.HeaderNameXRequestedWith,
	}

	fixtures.RunVectors(t, "http.message.constant.header-name.value", func(input any) (any, error) {
		return fixtures.VectorLookup(values, input), nil
	})
}

func TestHeaderValueVectors(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"BEARER": constant.HeaderValueBearer,
	}

	fixtures.RunVectors(t, "http.message.constant.header-value.value", func(input any) (any, error) {
		return fixtures.VectorLookup(values, input), nil
	})
}

func TestPortIsValidVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.constant.port.is-valid", func(input any) (any, error) {
		return constant.IsValidPort(fixtures.VectorInt(input)), nil
	})
}

func TestPortValueVectors(t *testing.T) {
	t.Parallel()

	values := map[string]int{
		"MIN":   constant.PortMin,
		"MAX":   constant.PortMax,
		"HTTP":  constant.PortHttp,
		"HTTPS": constant.PortHttps,
	}

	fixtures.RunVectors(t, "http.message.constant.port.value", func(input any) (any, error) {
		return fixtures.VectorLookup(values, input), nil
	})
}

func TestProtocolVersionFromVectors(t *testing.T) {
	t.Parallel()

	values := map[string]constant.ProtocolVersion{
		"1.0": constant.ProtocolVersionV1,
		"1.1": constant.ProtocolVersionV11,
		"2":   constant.ProtocolVersionV2,
		"3":   constant.ProtocolVersionV3,
	}

	fixtures.RunVectors(t, "http.message.enum.protocol-version.from", func(input any) (any, error) {
		return string(fixtures.VectorLookup(values, input)), nil
	})
}

func TestRequestMethodFromVectors(t *testing.T) {
	t.Parallel()

	values := map[string]constant.RequestMethod{
		"GET":     constant.RequestMethodGet,
		"HEAD":    constant.RequestMethodHead,
		"POST":    constant.RequestMethodPost,
		"PUT":     constant.RequestMethodPut,
		"DELETE":  constant.RequestMethodDelete,
		"CONNECT": constant.RequestMethodConnect,
		"OPTIONS": constant.RequestMethodOptions,
		"TRACE":   constant.RequestMethodTrace,
		"PATCH":   constant.RequestMethodPatch,
		"ANY":     constant.RequestMethodAny,
	}

	fixtures.RunVectors(t, "http.message.enum.request-method.from", func(input any) (any, error) {
		return string(fixtures.VectorLookup(values, input)), nil
	})
}

func TestRequestMethodAllVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.request-method.all", func(_ any) (any, error) {
		return constant.GetAllRequestMethods(), nil
	})
}

func TestSameSiteValueVectors(t *testing.T) {
	t.Parallel()

	values := map[string]constant.SameSite{
		"NONE":   constant.SameSiteNone,
		"LAX":    constant.SameSiteLax,
		"STRICT": constant.SameSiteStrict,
	}

	fixtures.RunVectors(t, "http.message.enum.same-site.value", func(input any) (any, error) {
		return string(fixtures.VectorLookup(values, input)), nil
	})
}

func TestStatusCodeAsPhraseVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.status-code.as-phrase", func(input any) (any, error) {
		return constant.StatusCode(fixtures.VectorInt(input)).GetText(), nil
	})
}

func TestStatusCodeCodeVectors(t *testing.T) {
	t.Parallel()

	values := map[string]constant.StatusCode{
		"CONTINUE":                        constant.StatusCodeContinue,
		"SWITCHING_PROTOCOLS":             constant.StatusCodeSwitchingProtocols,
		"PROCESSING":                      constant.StatusCodeProcessing,
		"EARLY_HINTS":                     constant.StatusCodeEarlyHints,
		"OK":                              constant.StatusCodeOk,
		"CREATED":                         constant.StatusCodeCreated,
		"ACCEPTED":                        constant.StatusCodeAccepted,
		"NON_AUTHORITATIVE_INFORMATION":   constant.StatusCodeNonAuthoritativeInformation,
		"NO_CONTENT":                      constant.StatusCodeNoContent,
		"RESET_CONTENT":                   constant.StatusCodeResetContent,
		"PARTIAL_CONTENT":                 constant.StatusCodePartialContent,
		"MULTI_STATUS":                    constant.StatusCodeMultiStatus,
		"ALREADY_REPORTED":                constant.StatusCodeAlreadyReported,
		"IM_USED":                         constant.StatusCodeImUsed,
		"MULTIPLE_CHOICES":                constant.StatusCodeMultipleChoices,
		"MOVED_PERMANENTLY":               constant.StatusCodeMovedPermanently,
		"FOUND":                           constant.StatusCodeFound,
		"SEE_OTHER":                       constant.StatusCodeSeeOther,
		"NOT_MODIFIED":                    constant.StatusCodeNotModified,
		"USE_PROXY":                       constant.StatusCodeUseProxy,
		"TEMPORARY_REDIRECT":              constant.StatusCodeTemporaryRedirect,
		"PERMANENT_REDIRECT":              constant.StatusCodePermanentRedirect,
		"BAD_REQUEST":                     constant.StatusCodeBadRequest,
		"UNAUTHORIZED":                    constant.StatusCodeUnauthorized,
		"PAYMENT_REQUIRED":                constant.StatusCodePaymentRequired,
		"FORBIDDEN":                       constant.StatusCodeForbidden,
		"NOT_FOUND":                       constant.StatusCodeNotFound,
		"METHOD_NOT_ALLOWED":              constant.StatusCodeMethodNotAllowed,
		"NOT_ACCEPTABLE":                  constant.StatusCodeNotAcceptable,
		"PROXY_AUTHENTICATION_REQUIRED":   constant.StatusCodeProxyAuthenticationRequired,
		"REQUEST_TIMEOUT":                 constant.StatusCodeRequestTimeout,
		"CONFLICT":                        constant.StatusCodeConflict,
		"GONE":                            constant.StatusCodeGone,
		"LENGTH_REQUIRED":                 constant.StatusCodeLengthRequired,
		"PRECONDITION_FAILED":             constant.StatusCodePreconditionFailed,
		"CONTENT_TOO_LARGE":               constant.StatusCodeContentTooLarge,
		"PAYLOAD_TOO_LARGE":               constant.StatusCodeContentTooLarge,
		"URI_TOO_LONG":                    constant.StatusCodeUriTooLong,
		"UNSUPPORTED_MEDIA_TYPE":          constant.StatusCodeUnsupportedMediaType,
		"RANGE_NOT_SATISFIABLE":           constant.StatusCodeRangeNotSatisfiable,
		"EXPECTATION_FAILED":              constant.StatusCodeExpectationFailed,
		"IM_A_TEAPOT":                     constant.StatusCodeImATeapot,
		"I_AM_A_TEAPOT":                   constant.StatusCodeImATeapot,
		"MISDIRECTED_REQUEST":             constant.StatusCodeMisdirectedRequest,
		"UNPROCESSABLE_CONTENT":           constant.StatusCodeUnprocessableContent,
		"UNPROCESSABLE_ENTITY":            constant.StatusCodeUnprocessableContent,
		"LOCKED":                          constant.StatusCodeLocked,
		"FAILED_DEPENDENCY":               constant.StatusCodeFailedDependency,
		"TOO_EARLY":                       constant.StatusCodeTooEarly,
		"UPGRADE_REQUIRED":                constant.StatusCodeUpgradeRequired,
		"PRECONDITION_REQUIRED":           constant.StatusCodePreconditionRequired,
		"TOO_MANY_REQUESTS":               constant.StatusCodeTooManyRequests,
		"REQUEST_HEADER_FIELDS_TOO_LARGE": constant.StatusCodeRequestHeaderFieldsTooLarge,
		"UNAVAILABLE_FOR_LEGAL_REASONS":   constant.StatusCodeUnavailableForLegalReasons,
		"INTERNAL_SERVER_ERROR":           constant.StatusCodeInternalServerError,
		"NOT_IMPLEMENTED":                 constant.StatusCodeNotImplemented,
		"BAD_GATEWAY":                     constant.StatusCodeBadGateway,
		"SERVICE_UNAVAILABLE":             constant.StatusCodeServiceUnavailable,
		"GATEWAY_TIMEOUT":                 constant.StatusCodeGatewayTimeout,
		"HTTP_VERSION_NOT_SUPPORTED":      constant.StatusCodeHttpVersionNotSupported,
		"VARIANT_ALSO_NEGOTIATES":         constant.StatusCodeVariantAlsoNegotiates,
		"INSUFFICIENT_STORAGE":            constant.StatusCodeInsufficientStorage,
		"LOOP_DETECTED":                   constant.StatusCodeLoopDetected,
		"NOT_EXTENDED":                    constant.StatusCodeNotExtended,
		"NOT_EXTENDED_OBSOLETED":          constant.StatusCodeNotExtended,
		"NETWORK_AUTHENTICATION_REQUIRED": constant.StatusCodeNetworkAuthenticationRequired,
	}

	fixtures.RunVectors(t, "http.message.enum.status-code.code", func(input any) (any, error) {
		return fixtures.VectorLookup(values, input).Code(), nil
	})
}

func TestStatusCodeIsClientErrorVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.status-code.is-client-error", func(input any) (any, error) {
		return constant.StatusCode(fixtures.VectorInt(input)).IsClientError(), nil
	})
}

func TestStatusCodeIsErrorVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.status-code.is-error", func(input any) (any, error) {
		return constant.StatusCode(fixtures.VectorInt(input)).IsError(), nil
	})
}

func TestStatusCodeIsRedirectVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.status-code.is-redirect", func(input any) (any, error) {
		return constant.StatusCode(fixtures.VectorInt(input)).IsRedirect(), nil
	})
}

func TestStatusCodeIsServerErrorVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.enum.status-code.is-server-error", func(input any) (any, error) {
		return constant.StatusCode(fixtures.VectorInt(input)).IsServerError(), nil
	})
}

func TestUploadErrorValueVectors(t *testing.T) {
	t.Parallel()

	values := map[string]constant.UploadError{
		"OK":         constant.UploadErrorOk,
		"INI_SIZE":   constant.UploadErrorIniSize,
		"FORM_SIZE":  constant.UploadErrorFormSize,
		"PARTIAL":    constant.UploadErrorPartial,
		"NO_FILE":    constant.UploadErrorNoFile,
		"NO_TMP_DIR": constant.UploadErrorNoTmpDir,
		"CANT_WRITE": constant.UploadErrorCantWrite,
		"EXTENSION":  constant.UploadErrorExtension,
	}

	fixtures.RunVectors(t, "http.message.file.enum.upload-error.value", func(input any) (any, error) {
		return int(fixtures.VectorLookup(values, input)), nil
	})
}

func TestModeIsReadableVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.stream.factory.stream-factory.is-mode-readable", func(input any) (any, error) {
		return constant.Mode(fixtures.VectorString(input)).IsReadable(), nil
	})
}

func TestModeIsWritableVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunVectors(t, "http.message.stream.factory.stream-factory.is-mode-writeable", func(input any) (any, error) {
		return constant.Mode(fixtures.VectorString(input)).IsWritable(), nil
	})
}
