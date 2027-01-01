# Upgrade Guide

What to change in an application when it moves to the next major version. The
newest version comes first.

## From 26 to 27

### Before You Start

Upgrade the application to the latest version 26 release first. This guide starts
from that release.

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
