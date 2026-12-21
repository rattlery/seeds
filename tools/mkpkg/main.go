// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

// Command mkpkg writes rattlery.json and the canonical archive of one seed package.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rattlery/core/archive"
	"github.com/rattlery/core/manifest"
)

type meta struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description"`
	Keywords    []string       `json:"keywords"`
	License     string         `json:"license"`
	Deps        []manifest.Dep `json:"deps"`
}

var skipped = map[string]bool{"rattlery.json": true, "bazel-bin": true, "bazel-out": true, "bazel-testlogs": true}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "mkpkg:", err)
	os.Exit(1)
}

func stage(from, to string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if skipped[entry.Name()] {
			continue
		}

		src, dst := filepath.Join(from, entry.Name()), filepath.Join(to, entry.Name())
		if entry.IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}

			if err := stage(src, dst); err != nil {
				return err
			}

			continue
		}

		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}

		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}

	return nil
}

func pack(dir string) ([]byte, error) {
	var buf bytes.Buffer
	if err := archive.Write(&buf, os.DirFS(dir)); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func main() {
	dir := flag.String("dir", "", "package folder")
	toolchain := flag.String("toolchain", "", "toolchain hash, sha256:<hex>")
	out := flag.String("out", ".", "folder for the archive")
	flag.Parse()

	raw, err := os.ReadFile(filepath.Join(*dir, "package.json"))
	if err != nil {
		fail(err)
	}

	var info meta
	if err := json.Unmarshal(raw, &info); err != nil {
		fail(err)
	}

	stagedir, err := os.MkdirTemp("", "mkpkg")
	if err != nil {
		fail(err)
	}
	defer func() { _ = os.RemoveAll(stagedir) }()

	if err := stage(*dir, stagedir); err != nil {
		fail(err)
	}

	source, err := pack(stagedir)
	if err != nil {
		fail(err)
	}

	man := manifest.Manifest{
		Name: info.Name, Version: info.Version, Description: info.Description, Keywords: info.Keywords, License: info.License,
		Toolchain: *toolchain, Deps: info.Deps,
		Files: []manifest.File{{Role: "source", Hash: manifest.Hash(source), Size: int64(len(source))}},
	}

	key, code := manifest.CacheKey(man)
	if code != "" {
		fail(code)
	}

	man.CacheKey = key

	text, err := manifest.Encode(man)
	if err != nil {
		fail(err)
	}

	if err := os.WriteFile(filepath.Join(stagedir, "rattlery.json"), text, 0o644); err != nil {
		fail(err)
	}

	if err := os.WriteFile(filepath.Join(*dir, "rattlery.json"), text, 0o644); err != nil {
		fail(err)
	}

	final, err := pack(stagedir)
	if err != nil {
		fail(err)
	}

	id := manifest.Hash(final)
	name := filepath.Join(*out, fmt.Sprintf("%s-%s.tar", filepath.Base(*dir), info.Version))

	if err := os.WriteFile(name, final, 0o644); err != nil {
		fail(err)
	}

	fmt.Println(name, id, "manifest", manifest.Hash(text))
}
