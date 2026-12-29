// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func shared(file string) bool {
	switch file {
	case "MODULE.bazel", "MODULE.bazel.lock", "BUILD.bazel", ".bazelrc", ".bazelversion",
		".github/workflows/build-check.yml", ".github/scripts/plain-caller.sh":
		return true
	default:
		return false
	}
}

func packageDeps(root string) (map[string][]string, error) {
	manifests, err := filepath.Glob(filepath.Join(root, "*", "package.json"))
	if err != nil {
		return nil, fmt.Errorf("list packages: %w", err)
	}

	deps := map[string][]string{}

	for _, file := range manifests {
		dir := filepath.Dir(file)

		info, err := readMeta(dir)
		if err != nil {
			return nil, err
		}

		rules, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "BUILD.bazel")))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read BUILD.bazel: %w", err)
		}

		var uses []string
		for _, dep := range info.Deps {
			uses = append(uses, path.Base(dep.Name))
		}

		for _, label := range strings.Split(string(rules), `"//`)[1:] {
			label, _, _ = strings.Cut(label, `"`)
			label, _, _ = strings.Cut(label, ":")
			uses = append(uses, label)
		}

		deps[filepath.Base(dir)] = uses
	}

	return deps, nil
}

type change struct {
	dirs map[string]bool
	all  bool
}

func readChange(changed io.Reader) (change, error) {
	found := change{dirs: map[string]bool{}, all: false}
	lines := bufio.NewScanner(changed)

	for lines.Scan() {
		file := lines.Text()
		dir, _, nested := strings.Cut(file, "/")
		found.all = found.all || shared(file)

		if path.Dir(file) == ".github/plain-callers" {
			found.dirs[strings.TrimSuffix(path.Base(file), ".rt")] = true
		}

		if nested && path.Ext(file) != ".md" {
			found.dirs[dir] = true
		}
	}

	err := lines.Err()
	if err != nil {
		return found, fmt.Errorf("read changed files: %w", err)
	}

	return found, nil
}

func addDependents(touched map[string]bool, deps map[string][]string) {
	isTouched := func(name string) bool { return touched[name] }

	for grew := true; grew; {
		grew = false

		for name, uses := range deps {
			if !touched[name] && slices.ContainsFunc(uses, isTouched) {
				touched[name], grew = true, true
			}
		}
	}
}

// affected names the packages to prove for the changed files, one path per line.
func affected(root string, changed io.Reader) ([]string, error) {
	deps, err := packageDeps(root)
	if err != nil {
		return nil, err
	}

	found, err := readChange(changed)
	if err != nil {
		return nil, err
	}

	addDependents(found.dirs, deps)

	names := []string{}

	for name := range deps {
		if found.all || found.dirs[name] {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	return names, nil
}

func printAffected(root string, changed io.Reader, out io.Writer) error {
	names, err := affected(root, changed)
	if err != nil {
		return err
	}

	err = json.NewEncoder(out).Encode(names)
	if err != nil {
		return fmt.Errorf("print packages: %w", err)
	}

	return nil
}
