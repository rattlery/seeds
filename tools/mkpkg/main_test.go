// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func built(t *testing.T) []byte {
	t.Helper()

	out := t.TempDir()

	err := build("../../adler32", "sha256:"+string(bytes.Repeat([]byte("a"), 64)), out, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Clean(filepath.Join(out, archiveFile)))
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestBuildIsReproducible(t *testing.T) {
	t.Parallel()

	if !bytes.Equal(built(t), built(t)) {
		t.Error("two builds of the same package differ")
	}
}

func TestPendingSkipsSigned(t *testing.T) {
	t.Parallel()

	folder, signatures := t.TempDir(), t.TempDir()
	for _, name := range []string{"hex-0.1.0", "ini-0.2.0", sharedCache} {
		err := os.Mkdir(filepath.Join(folder, name), dirMode)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := os.WriteFile(filepath.Join(signatures, "hex-0.1.0.sig"), nil, fileMode)
	if err != nil {
		t.Fatal(err)
	}

	got, err := pending(folder, signatures)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(got, []string{"ini-0.2.0"}) {
		t.Errorf("pending = %q", got)
	}
}
