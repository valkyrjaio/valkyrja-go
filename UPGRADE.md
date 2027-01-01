# Upgrade Guide

What to change in an application when it moves to the next major version. The
newest version comes first.

## From 26 to 27

### Before You Start

Upgrade the application to the latest version 26 release first. This guide starts
from that release.

### Application

#### The application key has no default

This change affects an application that reads `GetKey()` and does not set `Key`, and an
application that uses the constant `data.DefaultKey`. `NewConfig` now leaves `Key` empty. In
version 26 it is `some_secret_app_key`. The constant is removed.

The default was a published key, because every installation of the framework carried the
same one. No component of the framework reads the key.

1. Set `Key` to a secret of your own. Read it from the secret store of the deployment:

   ```go
   // Before
   config := data.NewConfig(&provider.ApplicationComponentProvider{})

   // After
   config := data.NewConfig(&provider.ApplicationComponentProvider{})
   config.Key = os.Getenv("APP_KEY")

   if config.Key == "" {
       panic("APP_KEY is not set")
   }
   ```

2. Encrypt or sign again each value that you protected with the version 26 default.

Warning: the framework does not check the key. Code that encrypts or signs with an empty key
can run without an error, so make your application fail when the key is empty.

#### `PublishProviderCallbacks()` returns an error, and the provider walk keeps a repeat

This change affects each application that calls `PublishProviderCallbacks()`, or that has its
own implementation of `ApplicationContract`. It also affects an application with a component
provider that names itself, directly or through the components that it needs. Version 26 skips
such a provider without a report, or its walk never ends where a provider list constructs a
provider with a field. Version 27 returns an `ApplicationProviderCycleError` of the package
`application/throwable/exception`.

1. Read the error. An application that does not call the method gets no error for a cycle, and
   its provider lists are empty:

   ```go
   // Before
   app.PublishProviderCallbacks()

   // After
   err := app.PublishProviderCallbacks()
   if err != nil {
       return err
   }
   ```

   Add the return value to your own implementation of the contract:

   ```go
   // Before
   func (a *AppApplication) PublishProviderCallbacks()

   // After
   func (a *AppApplication) PublishProviderCallbacks() error
   ```

2. Break each cycle in the provider lists. The message of the error names the path. The walk
   compares types, so a provider cannot name another instance of its own type.
3. Expect a provider that the tree names twice to be there twice in `GetProviders()`,
   `GetContainerProviders()`, `GetEventProviders()`, `GetCliProviders()` and
   `GetHttpProviders()`. Version 26 returns the same instance once. The provider also registers
   twice, so the last registration decides where two providers register the same key or the same
   name.

### Http

#### The UUID and VLID route patterns reject a value that no version generates

This change affects an application that matches a value with `constant.RegexVlid`,
`constant.RegexUuid` or the pattern of one UUID version, such as `constant.RegexUuidV4`, of
the package `http/routing/constant`. The pattern no longer matches these values:

- A UUID with a fourth group that does not start with `8`, `9`, `a` or `b`, in either case.
- For `RegexUuid`, a UUID with a version digit outside `1` to `8`. The nil UUID and the max
  UUID are two of them.
- For `RegexVlid`, a value with a length that does not belong to its version. Version 1 has
  26 characters, version 2 has 30, version 3 has 22, and version 4 has 18.

Where an application matches a path with one of these patterns, a path with such a value no
longer matches that route. For `RegexUuid`, this includes a path that uses the nil UUID for
"none".

Where your code must match one of these values, use a pattern of your own:

```go
// Before
pattern := constant.RegexUuid

// After
pattern := `[0-9A-Fa-f]{8}(?:-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}`
```

For a VLID, use a pattern that accepts each length with each version:

```go
// Before
pattern := constant.RegexVlid

// After
vlidPart := `[0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]`
pattern := `[0-7]` + vlidPart + `{12}[1-4]` + vlidPart + `{4}(?:` + vlidPart + `{4}){0,3}`
```

#### The 413, 418, 422 and 510 status codes have their current names

This change affects an application that uses one of these constants of the package
`http/message/constant`.
It also affects an application, a client or a test that compares the reason phrase.

| Code | Version 26                       | Version 27                       | Source of the current name |
| :--- | :------------------------------- | :------------------------------- | :------------------------- |
| 413  | `StatusCodePayloadTooLarge`      | `StatusCodeContentTooLarge`      | RFC 9110, section 15.5.14  |
| 418  | `StatusCodeIAmATeapot`           | `StatusCodeImATeapot`            | RFC 2324, section 2.3.2    |
| 422  | `StatusCodeUnprocessableEntity`  | `StatusCodeUnprocessableContent` | RFC 9110, section 15.5.21  |
| 510  | `StatusCodeNotExtendedObsoleted` | `StatusCodeNotExtended`          | RFC 2774, section 7        |

The reason phrases of 413, 418 and 422 change too:

| Code | Version 26             | Version 27              |
| :--- | :--------------------- | :---------------------- |
| 413  | `Payload Too Large`    | `Content Too Large`     |
| 418  | `I Am A Teapot`        | `I'm a teapot`          |
| 422  | `Unprocessable Entity` | `Unprocessable Content` |

The version 26 names of 413 and 422 come from RFC 7231, section 6.5.11, and from
RFC 4918, section 11.2. RFC 9110 gives these codes the current names. RFC 9110 lists 418
as unused, so its name is the phrase of RFC 2324. In the IANA registry, "OBSOLETED" is a
remark on 510 and not a part of its name. The numbers do not change.

1. Replace each name.
2. Replace a phrase that your code compares. Compare the number instead where you can.

```go
// Before
status := constant.StatusCodeUnprocessableEntity

// After
status := constant.StatusCodeUnprocessableContent
```

### Cli

#### The codes for a missing input and an unknown user have their `sysexits.h` values

This change affects a script that compares the exit status of a command, and code that writes
one of these two codes as a number. Every other code stays the same.

| Case              | Version 26 | Version 27 |
| :---------------- | :--------- | :--------- |
| `ExitCodeNoInput` | 67         | 66         |
| `ExitCodeNoUser`  | 68         | 67         |

Warning: 67 means a missing input in version 26, and an unknown user in version 27. Change a
script and the application in the same release:

```bash
# Before
bin/app import users.csv
[[ $? -eq 67 ]] && echo 'The file does not exist.'

# After
bin/app import users.csv
[[ $? -eq 66 ]] && echo 'The file does not exist.'
```

### Event

#### `SetListenersForEvent()` replaces the listeners of the event

This change affects an application that calls `SetListenersForEvent()` or `SetListenersForEventByID()` for an
event that holds listeners already. Each method now removes the listeners of the event
before it registers the new ones. In version 26 it keeps them.

Call `AddListener()` for each listener to keep the ones that are there:

```go
// Before
collection.SetListenersForEventByID(eventID, listener)

// After
collection.AddListener(listener.WithEventID(eventID))
```

Give a listener a name of its own for each event. When two events share a listener
by name, the other event no longer runs it.

### Validation

#### `ValidateRules()` of the validator is now `IsValid()`

This change affects an application that has its own implementation of
`ValidatorContract`, or that calls `ValidateRules()` on one.

Rename the method and each call:

```go
// Before
func (v *Validator) ValidateRules() bool

// After
func (v *Validator) IsValid() bool
```
