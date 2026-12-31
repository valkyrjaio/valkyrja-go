/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package fixtures holds the loader and the runner that the tests use to
// consume the test vectors of the architecture repository.
package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// PathVariable is the environment variable that holds the path to the
// architecture checkout.
const PathVariable = "VALKYRJA_VECTORS_PATH"

// ErrNoArchitectureCheckout is returned when PathVariable names no
// architecture checkout.
var ErrNoArchitectureCheckout = errors.New(
	"set " + PathVariable + " to the absolute path of an architecture checkout at the pinned revision",
)

// ErrNoVectors is returned for an operation that has no vector file.
var ErrNoVectors = errors.New("no vectors exist for the operation")

// ErrNoCases is returned for a vector file that holds no case. Such a file would
// run no subtest, so the operation would read as consumed while nothing asserted
// anything.
var ErrNoCases = errors.New("the vector file holds no case")

// VectorCaseFixture is one case of a vector file.
type VectorCaseFixture struct {
	ID        string
	Component string
	Input     any
	Expect    any
	Throws    string
	Fails     bool
	Compare   string
	Declared  bool
}

// VectorLoaderFixture reads the vectors of one architecture checkout and the
// manifest of this repository.
type VectorLoaderFixture struct {
	architecturePath string
	manifestPath     string
}

// vectorFile is the shape of one vector file.
type vectorFile struct {
	Operation string           `json:"operation"`
	Compare   string           `json:"compare"`
	Cases     []map[string]any `json:"cases"`
}

// manifest is the shape of parity.json.
type manifest struct {
	Vectors    string   `json:"vectors"`
	Components []string `json:"components"`
}

// NewVectorLoaderFixture creates a loader for an architecture checkout and a
// manifest.
func NewVectorLoaderFixture(architecturePath string, manifestPath string) *VectorLoaderFixture {
	return &VectorLoaderFixture{
		architecturePath: architecturePath,
		manifestPath:     manifestPath,
	}
}

// NewVectorLoaderFixtureFromEnvironment creates a loader from the environment
// and the manifest at the root of this repository.
func NewVectorLoaderFixtureFromEnvironment() (*VectorLoaderFixture, error) {
	path := os.Getenv(PathVariable)

	if path == "" {
		return nil, ErrNoArchitectureCheckout
	}

	info, err := os.Stat(filepath.Join(path, "component")) //nolint:gosec // The variable names the architecture checkout to read.
	if err != nil || !info.IsDir() {
		return nil, ErrNoArchitectureCheckout
	}

	return NewVectorLoaderFixture(path, filepath.Join(GetRepositoryPath(), "parity.json")), nil
}

// GetRepositoryPath returns the absolute path to the root of this repository.
func GetRepositoryPath() string {
	// runtime.Caller reports a failure only when the frame is absent, and frame
	// zero is this call itself, so the lookup cannot fail and needs no guard.
	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // Only the file of this frame names the repository.

	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// Provide returns the cases of one operation.
func (l *VectorLoaderFixture) Provide(operation string) ([]VectorCaseFixture, error) {
	component, rest, _ := strings.Cut(operation, ".")
	path := filepath.Join(l.architecturePath, "component", component, "vectors", rest+".json")

	_, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("%w: `%s`", ErrNoVectors, operation)
	}

	var vector vectorFile

	err = readJSON(path, &vector)
	if err != nil {
		return nil, err
	}

	declared, err := l.GetDeclaredComponents()
	if err != nil {
		return nil, err
	}

	compare := vector.Compare
	if compare == "" {
		compare = "exact"
	}

	if len(vector.Cases) == 0 {
		return nil, fmt.Errorf("%w: `%s`", ErrNoCases, operation)
	}

	cases := make([]VectorCaseFixture, 0, len(vector.Cases))

	for _, raw := range vector.Cases {
		id, _ := raw["id"].(string)
		throws, _ := raw["throws"].(string)
		fails, _ := raw["fails"].(bool)

		cases = append(cases, VectorCaseFixture{
			ID:        id,
			Component: component,
			Input:     raw["input"],
			Expect:    raw["expect"],
			Throws:    throws,
			Fails:     fails,
			Compare:   compare,
			Declared:  slices.Contains(declared, component),
		})
	}

	return cases, nil
}

// GetPinnedRevision returns the architecture revision that the manifest pins.
func (l *VectorLoaderFixture) GetPinnedRevision() (string, error) {
	var data manifest

	err := readJSON(l.manifestPath, &data)
	if err != nil {
		return "", err
	}

	return data.Vectors, nil
}

// GetCheckoutRevision returns the revision of the architecture checkout, and
// false when git reports nothing usable: the path is no checkout of its own, or
// a git command failed.
func (l *VectorLoaderFixture) GetCheckoutRevision() (string, bool) {
	// A copy inside another repository would report that repository's revision, so the top level must be the checkout.
	topLevel, err := l.runGit("rev-parse", "--show-toplevel")
	if err != nil || len(topLevel) == 0 || !isSamePath(topLevel[0], l.architecturePath) {
		return "", false
	}

	revision, err := l.runGit("rev-parse", "HEAD")
	if err != nil || len(revision) == 0 {
		return "", false
	}

	return revision[0], true
}

// GetCheckoutChanges returns one `git status --porcelain` line for each change
// under `component`, so a line carries a status code before its path. The
// vectors live there, and a change elsewhere in the checkout changes no case.
func (l *VectorLoaderFixture) GetCheckoutChanges() ([]string, error) {
	return l.runGit("status", "--porcelain", "--", "component")
}

// GetDeclaredComponents returns the components that the manifest declares.
func (l *VectorLoaderFixture) GetDeclaredComponents() ([]string, error) {
	var data manifest

	err := readJSON(l.manifestPath, &data)
	if err != nil {
		return nil, err
	}

	return data.Components, nil
}

// GetKnownComponents returns the components that have vectors in the
// architecture checkout.
func (l *VectorLoaderFixture) GetKnownComponents() ([]string, error) {
	directories, err := filepath.Glob(filepath.Join(l.architecturePath, "component", "*", "vectors"))
	if err != nil {
		return nil, fmt.Errorf("cannot list the components: %w", err)
	}

	components := make([]string, 0, len(directories))

	for _, directory := range directories {
		components = append(components, filepath.Base(filepath.Dir(directory)))
	}

	slices.Sort(components)

	return components, nil
}

// GetOperations returns the operation ids of one component.
func (l *VectorLoaderFixture) GetOperations(component string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(l.architecturePath, "component", component, "vectors", "*.json"))
	if err != nil {
		return nil, fmt.Errorf("cannot list the vectors of %s: %w", component, err)
	}

	operations := make([]string, 0, len(files))

	for _, file := range files {
		var vector vectorFile

		err = readJSON(file, &vector)
		if err != nil {
			return nil, err
		}

		operations = append(operations, vector.Operation)
	}

	slices.Sort(operations)

	return operations, nil
}

// ResolveFixtures replaces each fixture reference in an input with the path of
// a fresh copy of the fixture in a directory.
func (l *VectorLoaderFixture) ResolveFixtures(component string, input any, directory string) (any, error) {
	switch value := input.(type) {
	case map[string]any:
		if fixture, ok := value["fixture"].(string); ok && len(value) == 1 {
			return l.copyFixture(component, fixture, directory)
		}

		resolved := make(map[string]any, len(value))

		for key, item := range value {
			path, err := l.ResolveFixtures(component, item, directory)
			if err != nil {
				return nil, err
			}

			resolved[key] = path
		}

		return resolved, nil
	case []any:
		resolved := make([]any, 0, len(value))

		for _, item := range value {
			path, err := l.ResolveFixtures(component, item, directory)
			if err != nil {
				return nil, err
			}

			resolved = append(resolved, path)
		}

		return resolved, nil
	default:
		return input, nil
	}
}

// writeFixtureFile writes the copy of a fixture. No input reaches a failed write,
// because the directory is one that this package just created and the name is
// that of a file it just read. A full, read-only or failing filesystem is what
// fails the write, so a test replaces this variable to reach the guard that
// reports it.
var writeFixtureFile = os.WriteFile

// copyFixture copies one fixture into a new directory, and returns the path of
// the copy.
func (l *VectorLoaderFixture) copyFixture(component string, fixture string, directory string) (string, error) {
	source := filepath.Join(l.architecturePath, "component", component, "fixtures", fixture)

	target, err := os.MkdirTemp(directory, "valkyrja-vector-")
	if err != nil {
		return "", fmt.Errorf("cannot create a directory for the fixture %s: %w", source, err)
	}

	target = filepath.Join(target, filepath.Base(source))

	// A fixture is a small test input, so the copy reads it whole rather than
	// stream it, which leaves one failure to report for the read and one for the
	// write.
	contents, err := os.ReadFile(source) //nolint:gosec // The path comes from a vector of the pinned architecture checkout.
	if err != nil {
		return "", fmt.Errorf("cannot copy the fixture %s: %w", source, err)
	}

	err = writeFixtureFile(target, contents, 0o600)
	if err != nil {
		return "", fmt.Errorf("cannot copy the fixture %s: %w", source, err)
	}

	return target, nil
}

// runGit runs a git command in the architecture checkout, and returns its
// output lines.
func (l *VectorLoaderFixture) runGit(arguments ...string) ([]string, error) {
	command := exec.CommandContext( //nolint:gosec // The arguments are fixed by the caller.
		context.Background(),
		"git",
		append([]string{"-C", l.architecturePath}, arguments...)...,
	)

	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s failed: %w", strings.Join(arguments, " "), err)
	}

	lines := strings.Split(strings.TrimRight(string(output), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}

	return lines, nil
}

// isSamePath reports whether two paths name the same directory once each
// symbolic link is resolved.
func isSamePath(first string, second string) bool {
	firstPath, firstErr := filepath.EvalSymlinks(first)
	secondPath, secondErr := filepath.EvalSymlinks(second)

	// EvalSymlinks returns an empty path only together with a failure, and it
	// resolves an empty path to the working directory, so a path it did not
	// resolve never equals one it did. Either check alone therefore rejects a pair
	// that neither resolved, which is why dropping both is the one change here
	// that reports such a pair as the same path.
	return firstErr == nil && secondErr == nil && firstPath == secondPath
}

// readJSON reads a JSON file, and keeps each number as written.
func readJSON(path string, target any) error {
	contents, err := os.ReadFile(path) //nolint:gosec // The path names a vector file or the manifest.
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.UseNumber()

	err = decoder.Decode(target)
	if err != nil {
		return fmt.Errorf("cannot decode %s: %w", path, err)
	}

	return nil
}
