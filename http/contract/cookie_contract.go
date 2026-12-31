/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

//nolint:interfacebloat // Parity with the PHP reference implementation.
type CookieContract interface {
	ValueContract

	// Delete returns a copy of the cookie that tells the client to remove it.
	Delete() CookieContract

	// GetMaxAge returns the number of seconds until the cookie expires.
	GetMaxAge() int

	// GetName returns the name of the cookie.
	GetName() string

	// WithName returns a copy of the cookie under another name.
	WithName(name string) CookieContract

	// GetValue returns the value of the cookie.
	GetValue() string

	// WithValue returns a copy of the cookie with another value.
	WithValue(value string) CookieContract

	// GetExpire returns the time that the cookie expires at.
	GetExpire() int

	// WithExpire returns a copy of the cookie that expires at another time.
	WithExpire(expire int) CookieContract

	// GetPath returns the path that the cookie applies to.
	GetPath() string

	// WithPath returns a copy of the cookie for another path.
	WithPath(path string) CookieContract

	// GetDomain returns the domain that the cookie applies to.
	GetDomain() string

	// WithDomain returns a copy of the cookie for another domain.
	WithDomain(domain string) CookieContract

	// IsSecure reports whether the client sends the cookie over HTTPS only.
	IsSecure() bool

	// WithSecure returns a copy of the cookie with another secure flag.
	WithSecure(secure bool) CookieContract

	// IsHttpOnly reports whether a script on the client cannot read the cookie.
	IsHttpOnly() bool

	// WithHttpOnly returns a copy of the cookie with another HTTP-only flag.
	WithHttpOnly(httpOnly bool) CookieContract

	// IsRaw reports whether the client receives the value without encoding.
	IsRaw() bool

	// WithRaw returns a copy of the cookie with another raw flag.
	WithRaw(raw bool) CookieContract

	// GetSameSite returns the SameSite attribute of the cookie.
	GetSameSite() constant.SameSite

	// WithSameSite returns a copy of the cookie for another SameSite
	// attribute.
	WithSameSite(sameSite constant.SameSite) CookieContract
}
