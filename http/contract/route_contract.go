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
type RouteContract interface {
	// GetPath returns the path that the route matches.
	GetPath() string

	// WithPath returns a copy of the route for another path.
	WithPath(path string) RouteContract

	// WithAddedPath returns a copy of the route with the path added to the one
	// it holds.
	WithAddedPath(path string) RouteContract

	// GetName returns the name of the route.
	GetName() string

	// WithName returns a copy of the route under another name.
	WithName(name string) RouteContract

	// WithAddedName returns a copy of the route with the name added to the one
	// it holds.
	WithAddedName(name string) RouteContract

	// GetHandler returns what the route runs.
	GetHandler() HttpHandlerFunc

	// WithHandler returns a copy of the route that runs another handler.
	WithHandler(handler HttpHandlerFunc) RouteContract

	// GetRequestMethods returns each request method that the route matches.
	GetRequestMethods() []constant.RequestMethod

	// HasRequestMethod reports whether the route matches the request method.
	HasRequestMethod(requestMethod constant.RequestMethod) bool

	// WithRequestMethods returns a copy of the route for other request
	// methods.
	WithRequestMethods(requestMethods ...constant.RequestMethod) RouteContract

	// WithAddedRequestMethods returns a copy of the route with the request
	// methods added to the ones it holds.
	WithAddedRequestMethods(requestMethods ...constant.RequestMethod) RouteContract

	// GetRouteMatchedMiddleware returns the binding key of each route-matched
	// middleware.
	GetRouteMatchedMiddleware() []string

	// WithRouteMatchedMiddleware returns a copy of the route with other
	// route-matched middleware.
	WithRouteMatchedMiddleware(middleware ...string) RouteContract

	// WithAddedRouteMatchedMiddleware returns a copy of the route with the
	// route-matched middleware appended.
	WithAddedRouteMatchedMiddleware(middleware ...string) RouteContract

	// GetRouteDispatchedMiddleware returns the binding key of each
	// route-dispatched middleware.
	GetRouteDispatchedMiddleware() []string

	// WithRouteDispatchedMiddleware returns a copy of the route with other
	// route-dispatched middleware.
	WithRouteDispatchedMiddleware(middleware ...string) RouteContract

	// WithAddedRouteDispatchedMiddleware returns a copy of the route with the
	// route-dispatched middleware appended.
	WithAddedRouteDispatchedMiddleware(middleware ...string) RouteContract

	// GetThrowableCaughtMiddleware returns the binding key of each
	// throwable-caught middleware.
	GetThrowableCaughtMiddleware() []string

	// WithThrowableCaughtMiddleware returns a copy of the route with other
	// throwable-caught middleware.
	WithThrowableCaughtMiddleware(middleware ...string) RouteContract

	// WithAddedThrowableCaughtMiddleware returns a copy of the route with the
	// throwable-caught middleware appended.
	WithAddedThrowableCaughtMiddleware(middleware ...string) RouteContract

	// GetSendingResponseMiddleware returns the binding key of each
	// sending-response middleware.
	GetSendingResponseMiddleware() []string

	// WithSendingResponseMiddleware returns a copy of the route with other
	// sending-response middleware.
	WithSendingResponseMiddleware(middleware ...string) RouteContract

	// WithAddedSendingResponseMiddleware returns a copy of the route with the
	// sending-response middleware appended.
	WithAddedSendingResponseMiddleware(middleware ...string) RouteContract

	// GetResponseSentMiddleware returns the binding key of each response-sent
	// middleware.
	GetResponseSentMiddleware() []string

	// WithResponseSentMiddleware returns a copy of the route with other
	// response-sent middleware.
	WithResponseSentMiddleware(middleware ...string) RouteContract

	// WithAddedResponseSentMiddleware returns a copy of the route with the
	// response-sent middleware appended.
	WithAddedResponseSentMiddleware(middleware ...string) RouteContract

	// HasRequestStruct reports whether the route names a request struct.
	HasRequestStruct() bool

	// GetRequestStruct returns the request struct of the route.
	GetRequestStruct() RequestStructContract

	// WithRequestStruct returns a copy of the route for another request
	// struct.
	WithRequestStruct(requestStruct RequestStructContract) RouteContract

	// HasResponseStruct reports whether the route names a response struct.
	HasResponseStruct() bool

	// GetResponseStruct returns the response struct of the route.
	GetResponseStruct() ResponseStructContract

	// WithResponseStruct returns a copy of the route for another response
	// struct.
	WithResponseStruct(responseStruct ResponseStructContract) RouteContract
}
