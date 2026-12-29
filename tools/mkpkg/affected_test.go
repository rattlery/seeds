// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAffected(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for file, text := range map[string]string{
		"base/package.json": `{}`,
		"mid/package.json":  `{}`,
		"mid/BUILD.bazel":   `deps = ["//base:base"]`,
		"top/package.json":  `{"deps":[{"name":"github.com/rattlery/mid"}]}`,
		"solo/package.json": `{}`,
	} {
		name := filepath.Join(root, file)

		err := os.MkdirAll(filepath.Dir(name), dirMode)
		if err != nil {
			t.Fatal(err)
		}

		err = os.WriteFile(name, []byte(text), fileMode)
		if err != nil {
			t.Fatal(err)
		}
	}

	all := []string{"base", "mid", "solo", "top"}

	for changed, want := range map[string][]string{
		"README.md\nbase/README.md\nsignatures/x.sig\n": {},
		"base/src/lib.rt\n":                             {"base", "mid", "top"},
		"solo/proofs/Lib.antt\n":                        {"solo"},
		"gone/src/lib.rt\n":                             {},
		"MODULE.bazel\n":                                all,
		".github/plain-callers/solo.rt\n":               all[2:3],
		".github/scripts/plain-caller.sh\n":             all,
		".github/workflows/build-check.yml\n":           all,
	} {
		got, err := affected(root, strings.NewReader(changed))
		if err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(got, want) {
			t.Errorf("affected(%q) = %v, want %v", changed, got, want)
		}
	}
}
