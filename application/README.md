# Application

## Introduction

The Application component is the root of a Valkyrja application. It holds the
container, the configuration, and the provider tree, and it walks that tree to
collect every provider that each component registers.

## The Kernel

`kernel.NewValkyrja` builds the application over a container and a configuration:

```go
app := kernel.NewValkyrja(manager.NewContainer(nil), data.NewConfig(
	&httpprovider.HttpComponentProvider{},
	&cliprovider.CliComponentProvider{},
))

err := app.PublishProviderCallbacks()
if err != nil {
	return err
}
```

The application reads the timezone that the configuration names as it starts.

`PublishProviderCallbacks` runs each callback of the configuration, and then walks
[the provider tree](#the-provider-tree). It returns an error for a cycle. It does not
walk the tree where the container holds the binding `valkyrja.container.data.ContainerData`,
which a callback can set, because the container data replaces the walk.

`ChildApplication` wraps a parent and reads the parent's providers. A worker that
serves several requests in one process builds one, so each request gets its own
container while the provider tree stays shared.

## The Provider Tree

A component provider names the components that it needs, and returns each
provider that its own component registers:

| Method                  | Returns                            |
| :---------------------- | :--------------------------------- |
| `GetComponentProviders` | Each component that this one needs |
| `GetContainerProviders` | Each service provider              |
| `GetEventProviders`     | Each listener provider             |
| `GetCliProviders`       | Each CLI route provider            |
| `GetHttpProviders`      | Each HTTP route provider           |

The application walks the tree once. Each component that a provider
needs comes before the provider itself. `GetProviders` returns every component
provider, including the ones a named component pulled in.

The walk keeps a provider each time the tree names it. A provider that two
components name registers twice, and the later registration replaces the earlier one.

A provider that names itself, directly or through the components that it needs, is a
cycle. `PublishProviderCallbacks` returns an `ApplicationProviderCycleError` for it, so
break the cycle in the provider lists. The walk compares the types of the providers,
because a provider list constructs new instances each time it runs.

Warning: only `PublishProviderCallbacks` reports a cycle. `GetProviders` and each getter
that reads it return no provider for a tree with a cycle, and no error.

The other ports declare a CLI variant and an HTTP variant that override
`getComponentProviders`. Go has no method override, so each variant is a provider
of its own.

## Configuration

`data.Config` is the configuration that every application holds. The other ports
give the constructor a default for each parameter; Go has no default parameter,
so `NewConfig` takes the providers and every other field takes its own default. A
caller changes a field afterwards.

| Field           | Default                             |
| :-------------- | :---------------------------------- |
| `Namespace`     | `App`                               |
| `Dir`           | The directory the process runs from |
| `Version`       | The framework version               |
| `Environment`   | `production`                        |
| `DebugMode`     | `false`                             |
| `Timezone`      | `UTC`                               |
| `Key`           | Empty                               |
| `DataPath`      | `App/Provider/Data`                 |
| `DataNamespace` | `App/Provider/Data`                 |

`CliConfig` and `HttpConfig` embed it and add the settings of their protocol.
Each one names the middleware that runs at every stage, by binding key, and each
list starts empty.

```go
config := data.NewHttpConfig(&httpprovider.HttpComponentProvider{})
config.DebugMode = true
config.RequestReceivedMiddleware = []string{"App.Http.Middleware.TrustProxies"}
```

Warning: a response carries what went wrong only in debug mode. A production
application leaves `DebugMode` false, so a failure never tells a client about the
inside of the application.

Warning: `Key` has no default. A default key is a published key, because every installation
of the framework carries the same one. Set `Key` to a secret of your own where the
application uses it.

## Directories

`application/directory` reads a path inside the application. A caller builds one
over the base directory, and reads each path from it:

```go
built := directory.NewDirectory(config.GetDir())

path := built.GetAppDirectory("Http/Controller")
```

| Method             | Returns                                      |
| :----------------- | :------------------------------------------- |
| `GetPath`          | A path under the base directory              |
| `GetBaseDirectory` | A path under the base directory              |
| `GetAppDirectory`  | A path under the application's own directory |
| `GetDataDirectory` | A path under the generated data directory    |

## Application Information

`application/constant` holds the framework's own version, its build date, and the
terminal art that the CLI prints:

| Constant               | Holds                                    |
| :--------------------- | :--------------------------------------- |
| `Version`              | The framework version                    |
| `VersionBuildDateTime` | When the release was built               |
| `Ascii`                | The word mark, drawn for a terminal      |
| `Icon`                 | The framework mark, drawn for a terminal |

## Service Registration

`ApplicationComponentProvider` names the container, which every application
needs, and registers no service of its own.

| Binding key                                       | Holds                  |
| :------------------------------------------------ | :--------------------- |
| `valkyrja.application.kernel.ApplicationContract` | The application        |
| `valkyrja.application.data.ConfigContract`        | The configuration      |
| `valkyrja.application.data.CliConfigContract`     | The CLI configuration  |
| `valkyrja.application.data.HttpConfigContract`    | The HTTP configuration |

A component reads its own settings from these keys. The container component's
publisher registers every service provider that the application names.
