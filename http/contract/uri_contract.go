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
type UriContract interface {
	// GetScheme returns the scheme of the URI.
	GetScheme() constant.Scheme

	// IsSecure reports whether the scheme is `https`.
	IsSecure() bool

	// GetAuthority returns the authority of the URI.
	GetAuthority() string

	// GetUsername returns the user name of the URI.
	GetUsername() string

	// GetPassword returns the password of the URI.
	GetPassword() string

	// GetUserInfo returns the user name and the password, separated by a colon.
	GetUserInfo() string

	// GetHost returns the host of the URI.
	GetHost() string

	// HasPort reports whether the URI names a port.
	HasPort() bool

	// GetPort returns the port of the URI.
	GetPort() int

	// GetHostPort returns the host and the port, separated by a colon.
	GetHostPort() string

	// GetSchemeHostPort returns the scheme, the host, and the port.
	GetSchemeHostPort() string

	// GetPath returns the path of the URI.
	GetPath() string

	// GetQuery returns the query string of the URI.
	GetQuery() string

	// GetFragment returns the fragment of the URI.
	GetFragment() string

	// WithScheme returns a copy of the URI for another scheme.
	WithScheme(scheme constant.Scheme) UriContract

	// WithUsername returns a copy of the URI for another user name.
	WithUsername(username string) UriContract

	// WithPassword returns a copy of the URI for another password.
	WithPassword(password string) UriContract

	// WithUserInfo returns a copy of the URI for another user name and
	// password.
	WithUserInfo(user string, password string) UriContract

	// WithHost returns a copy of the URI for another host.
	WithHost(host string) UriContract

	// WithPort returns a copy of the URI for another port.
	WithPort(port int) UriContract

	// WithPath returns a copy of the URI for another path.
	WithPath(path string) UriContract

	// WithQuery returns a copy of the URI for another query string.
	WithQuery(query string) UriContract

	// WithFragment returns a copy of the URI for another fragment.
	WithFragment(fragment string) UriContract

	// String returns the whole URI as a string.
	String() string
}
