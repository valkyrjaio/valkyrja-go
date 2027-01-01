/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package manager holds the container and the child container.
package manager

import (
	"maps"
	"sync"

	"github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	"github.com/valkyrjaio/valkyrja-go/v26/container/data"
	"github.com/valkyrjaio/valkyrja-go/v26/container/throwable/exception"
)

type containerInternal interface {
	contract.ContainerContract

	getSingletonWithoutChecks(id string) (any, bool, error)
	getServiceWithoutChecks(id string, arguments []any) (any, bool, error)
	getAliasedWithoutChecks(id string, arguments []any) (any, bool, error)
}

type Container struct {
	self containerInternal

	// mutex guards the maps, because goroutines share a parent container. No
	// method holds it while a factory or a publisher runs, because each one
	// calls back into the container.
	mutex      sync.RWMutex
	aliases    map[string]string
	instances  map[string]any
	services   map[string]contract.ServiceFactory
	singletons map[string]string
	callbacks  map[string]contract.PublishFunc
	published  map[string]bool
}

// NewContainer builds a container and loads the state into it. It accepts nil
// for an empty container.
func NewContainer(containerData contract.ContainerDataContract) *Container {
	container := &Container{
		aliases:    map[string]string{},
		instances:  map[string]any{},
		services:   map[string]contract.ServiceFactory{},
		singletons: map[string]string{},
		callbacks:  map[string]contract.PublishFunc{},
		published:  map[string]bool{},
	}

	container.self = container

	if containerData != nil {
		container.SetFromData(containerData)
	}

	return container
}

// GetData returns the container's state.
func (c *Container) GetData() contract.ContainerDataContract {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return data.NewContainerData(
		maps.Clone(c.aliases),
		maps.Clone(c.callbacks),
		maps.Clone(c.services),
		maps.Clone(c.singletons),
	)
}

// SetFromData merges the state into the container.
func (c *Container) SetFromData(containerData contract.ContainerDataContract) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	maps.Copy(c.aliases, containerData.GetAliases())
	maps.Copy(c.callbacks, containerData.GetCallbacks())
	maps.Copy(c.services, containerData.GetServices())
	maps.Copy(c.singletons, containerData.GetSingletons())
}

// Has reports whether the container resolves the binding key.
func (c *Container) Has(id string) bool {
	return c.self.IsDeferred(id) ||
		c.self.IsSingleton(id) ||
		c.self.IsService(id) ||
		c.self.IsAlias(id)
}

// Bind records a factory for the binding key.
func (c *Container) Bind(id string, factory contract.ServiceFactory) contract.ContainerContract {
	c.mutex.Lock()
	c.services[id] = factory
	c.published[id] = true
	c.mutex.Unlock()

	return c.self
}

// BindAlias records an alias that points to a binding key.
func (c *Container) BindAlias(alias string, id string) contract.ContainerContract {
	c.mutex.Lock()
	c.aliases[alias] = id
	c.mutex.Unlock()

	return c.self
}

// BindSingleton records a factory that the container calls once.
func (c *Container) BindSingleton(id string, factory contract.ServiceFactory) contract.ContainerContract {
	c.mutex.Lock()
	c.singletons[id] = id
	c.mutex.Unlock()

	c.self.Bind(id, factory)

	return c.self
}

// SetSingleton records an instance for the binding key.
func (c *Container) SetSingleton(id string, singleton any) contract.ContainerContract {
	c.mutex.Lock()
	c.instances[id] = singleton
	c.published[id] = true
	c.mutex.Unlock()

	return c.self
}

// IsAlias reports whether the binding key is an alias.
func (c *Container) IsAlias(id string) bool {
	c.mutex.RLock()
	_, found := c.aliases[id]
	c.mutex.RUnlock()

	return found
}

// IsService reports whether a factory is bound to the binding key.
func (c *Container) IsService(id string) bool {
	c.mutex.RLock()
	_, found := c.services[id]
	c.mutex.RUnlock()

	return found
}

// IsSingleton reports whether the binding key is a singleton binding or a
// singleton instance.
func (c *Container) IsSingleton(id string) bool {
	return c.self.IsSingletonBinding(id) || c.self.IsSingletonInstance(id)
}

// IsSingletonBinding reports whether the binding key is bound as a singleton.
func (c *Container) IsSingletonBinding(id string) bool {
	c.mutex.RLock()
	_, found := c.singletons[id]
	c.mutex.RUnlock()

	return found
}

// IsSingletonInstance reports whether an instance is set for the binding key.
func (c *Container) IsSingletonInstance(id string) bool {
	c.mutex.RLock()
	_, found := c.instances[id]
	c.mutex.RUnlock()

	return found
}

// Get resolves the binding key.
func (c *Container) Get(id string, arguments []any) (any, error) {
	c.publishUnpublishedProvided(id)

	singleton, found, err := c.self.getSingletonWithoutChecks(id)
	if err != nil {
		return nil, err
	}

	if found {
		return singleton, nil
	}

	service, found, err := c.self.getServiceWithoutChecks(id, arguments)
	if err != nil {
		return nil, err
	}

	if found {
		return service, nil
	}

	aliased, found, err := c.self.getAliasedWithoutChecks(id, arguments)
	if err != nil {
		return nil, err
	}

	if found {
		return aliased, nil
	}

	return nil, exception.NewContainerInvalidReferenceError(id)
}

// GetAliasedID returns the binding key that the alias points to, and reports
// whether the container holds the alias.
func (c *Container) GetAliasedID(alias string) (string, bool) {
	c.mutex.RLock()
	id, found := c.aliases[alias]
	c.mutex.RUnlock()

	return id, found
}

// GetAliased resolves the binding key as an alias.
func (c *Container) GetAliased(id string, arguments []any) (any, error) {
	aliased, found, err := c.self.getAliasedWithoutChecks(id, arguments)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, exception.NewContainerInvalidReferenceError(id)
	}

	return aliased, nil
}

// GetService resolves the binding key as a service.
func (c *Container) GetService(id string, arguments []any) (any, error) {
	c.publishUnpublishedProvided(id)

	service, found, err := c.self.getServiceWithoutChecks(id, arguments)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, exception.NewContainerInvalidReferenceError(id)
	}

	return service, nil
}

// GetSingleton resolves the binding key as a singleton.
func (c *Container) GetSingleton(id string) (any, error) {
	c.publishUnpublishedProvided(id)

	singleton, found, err := c.self.getSingletonWithoutChecks(id)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, exception.NewContainerInvalidReferenceError(id)
	}

	return singleton, nil
}

// Register records each publisher that the provider defers.
func (c *Container) Register(provider contract.ServiceProviderContract) error {
	for id, publisher := range provider.Publishers() {
		if publisher == nil {
			return exception.NewContainerInvalidPublishCallbackError(id)
		}

		c.mutex.Lock()
		c.callbacks[id] = publisher
		c.mutex.Unlock()
	}

	return nil
}

// IsDeferred reports whether a provider defers the binding key, and the key is
// not yet published.
func (c *Container) IsDeferred(id string) bool {
	c.mutex.RLock()
	_, found := c.callbacks[id]
	c.mutex.RUnlock()

	return found && !c.self.IsPublished(id)
}

// IsPublished reports whether the binding key is published already.
func (c *Container) IsPublished(id string) bool {
	c.mutex.RLock()
	_, found := c.published[id]
	c.mutex.RUnlock()

	return found
}

// Publish runs the deferred publisher for the binding key.
func (c *Container) Publish(id string) {
	c.mutex.RLock()
	publisher, found := c.callbacks[id]
	c.mutex.RUnlock()

	if !found {
		return
	}

	publisher(c.self)

	c.mutex.Lock()
	c.published[id] = true
	c.mutex.Unlock()
}

// getSingletonWithoutChecks resolves a singleton, and reports whether it
// resolved one. It records the instance the first time that it builds one.
func (c *Container) getSingletonWithoutChecks(id string) (any, bool, error) {
	c.mutex.RLock()
	instance, found := c.instances[id]
	c.mutex.RUnlock()

	if found {
		return instance, true, nil
	}

	if !c.self.IsSingletonBinding(id) {
		return nil, false, nil
	}

	singleton, found, err := c.self.getServiceWithoutChecks(id, nil)
	if err != nil {
		return nil, false, err
	}

	if !found {
		return nil, false, nil
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	// The factory or another goroutine can record the instance first, and the
	// first instance is the one every later caller reads.
	if recorded, exists := c.instances[id]; exists {
		return recorded, true, nil
	}

	c.instances[id] = singleton

	return singleton, true, nil
}

// getServiceWithoutChecks calls the factory for the binding key, and reports
// whether a factory is bound to it. It carries an error, because a child
// container reads the factory through its parent.
func (c *Container) getServiceWithoutChecks(id string, arguments []any) (any, bool, error) {
	c.mutex.RLock()
	factory, found := c.services[id]
	c.mutex.RUnlock()

	if !found {
		return nil, false, nil
	}

	return factory(c.self, arguments), true, nil
}

// getAliasedWithoutChecks resolves what the alias points to, and reports
// whether the binding key is an alias.
func (c *Container) getAliasedWithoutChecks(id string, arguments []any) (any, bool, error) {
	c.mutex.RLock()
	aliased, found := c.aliases[id]
	c.mutex.RUnlock()

	if !found {
		return nil, false, nil
	}

	resolved, err := c.self.Get(aliased, arguments)
	if err != nil {
		return nil, false, err
	}

	return resolved, true, nil
}

// publishUnpublishedProvided publishes the binding key where a provider defers
// it and nothing published it yet.
func (c *Container) publishUnpublishedProvided(id string) {
	if c.self.IsDeferred(id) {
		c.self.Publish(id)
	}
}
