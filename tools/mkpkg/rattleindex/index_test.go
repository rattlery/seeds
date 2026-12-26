// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/rattlery/core/archive"
	"github.com/rattlery/core/manifest"
)

const (
	full     = "github.com/rattlery/hex"
	plainBld = `# a comment
load("@rattle//bazel:rules.bzl", "rattle_library", "rattle_test")

rattle_library(
    name = "hex",
    deps = ["@rattle//library/std"],
)

rattle_test(
    name = "hex_test",
    size = "small",
    crate = ":hex",
)
`
)

type hub struct {
	files map[string][]byte
	rows  []release
}

func (h *hub) fetch(_ context.Context, address string) ([]byte, error) {
	if !strings.HasSuffix(address, "/index/"+full) {
		return h.files[address[strings.LastIndex(address, "/")+1:]], nil
	}

	var buf bytes.Buffer

	for _, row := range h.rows {
		err := json.NewEncoder(&buf).Encode(row)
		if err != nil {
			return nil, fmt.Errorf("encode: %w", err)
		}
	}

	return buf.Bytes(), nil
}

func mapped(data []byte) *fstest.MapFile {
	return &fstest.MapFile{Data: data, Mode: 0, ModTime: time.Time{}, Sys: nil}
}

func (h *hub) publish(t *testing.T, vers, build string) {
	t.Helper()

	source := []byte("pub fn f() {}\n")

	man := manifest.Manifest{
		Name:        full,
		Version:     vers,
		Description: "Hex",
		Keywords:    []string{},
		License:     "Apache-2.0",
		Toolchain:   "sha256:" + strings.Repeat("a", 64),
		Deps:        []manifest.Dep{},
		Files: []manifest.File{
			{Role: "source", Hash: manifest.Hash(source), Size: int64(len(source))},
		},
		CacheKey: "sha256:" + strings.Repeat("b", 64),
	}

	key, code := manifest.CacheKey(man)
	if code != "" {
		t.Fatal(code)
	}

	man.CacheKey = key

	meta, err := manifest.Encode(man)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer

	err = archive.Write(&buf, fstest.MapFS{
		"rattlery.json": mapped(
			meta,
		),
		"BUILD.bazel": mapped([]byte(build)),
		"src/lib.rt":  mapped(source),
	})
	if err != nil {
		t.Fatal(err)
	}

	sum := strings.TrimPrefix(manifest.Hash(buf.Bytes()), "sha256:")
	h.files[sum] = buf.Bytes()
	h.rows = append(
		h.rows,
		release{Vers: vers, Sha256: sum, Size: int64(buf.Len()), Index: len(h.rows), Yanked: false},
	)
}

func (h *hub) run(t *testing.T, out string) (int, error) {
	t.Helper()

	return update(t.Context(), &index{
		out: out, base: "https://files.example.com/i/", source: "https://hub.example.com",
		names: map[string]string{full: "hex"}, fetch: h.fetch,
	})
}

func contents(t *testing.T, out, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Clean(filepath.Join(out, name)))
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestIndexIsReproducibleAndOnlyAppends(t *testing.T) {
	t.Parallel()

	site := &hub{files: map[string][]byte{}, rows: nil}
	site.publish(t, "0.1.0", plainBld)

	out, again := t.TempDir(), t.TempDir()
	for _, folder := range []string{out, again} {
		added, err := site.run(t, folder)
		if err != nil || added != 1 {
			t.Fatal(added, err)
		}
	}

	const file, packed = "packages/he/hex.json", "archives/rattlery/hex-0.1.0.zip"

	for _, name := range []string{file, packed, "search.json"} {
		if !bytes.Equal(contents(t, out, name), contents(t, again, name)) {
			t.Error("two runs differ in", name)
		}
	}

	site.appends(t, out, file, packed)
}

func (h *hub) appends(t *testing.T, out, file, packed string) {
	t.Helper()

	lines, first := contents(t, out, file), contents(t, out, packed)

	h.publish(t, "0.2.0", plainBld)
	h.rows[0].Yanked = true

	added, err := h.run(t, out)
	if err != nil || added != 1 {
		t.Fatal(added, err)
	}

	after := contents(t, out, file)
	if !bytes.HasPrefix(after, lines) ||
		bytes.Count(after, []byte("\n")) != bytes.Count(lines, []byte("\n"))+2 {
		t.Errorf("not two lines appended: %s", after)
	}

	if !bytes.Equal(first, contents(t, out, packed)) {
		t.Error("a listed zip changed")
	}

	added, err = h.run(t, out)
	if err != nil || added != 0 || !bytes.Equal(after, contents(t, out, file)) {
		t.Error("a run with nothing new changed the file", added, err)
	}
}

func TestIndexRefusesWhatDoesNotTranslate(t *testing.T) {
	t.Parallel()

	for _, build := range []string{
		strings.Replace(plainBld, "deps =", "crate_edition = \"2021\",\n    deps =", 1),
		strings.Replace(plainBld, "library/std", "library/os", 1),
		plainBld + "exports_files([\"x\"])\n",
	} {
		site := &hub{files: map[string][]byte{}, rows: nil}
		site.publish(t, "0.1.0", build)

		_, err := site.run(t, t.TempDir())
		if !errors.Is(err, errRefused) {
			t.Error("not refused:", build, err)
		}
	}
}
