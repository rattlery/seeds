// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

// Command mkpkg writes rattlery.json and the canonical archive of one seed package.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/rattlery/core/archive"
	"github.com/rattlery/core/manifest"
)

const (
	dirMode  = 0o750
	fileMode = 0o600
)

type meta struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description"`
	Keywords    []string       `json:"keywords"`
	License     string         `json:"license"`
	Deps        []manifest.Dep `json:"deps"`
}

func skipped(name string) bool {
	switch name {
	case "rattlery.json", "bazel-bin", "bazel-out", "bazel-testlogs":
		return true
	default:
		return false
	}
}

func stage(from, dest string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		return fmt.Errorf("read %s: %w", from, err)
	}

	root, err := os.OpenRoot(dest)
	if err != nil {
		return fmt.Errorf("open %s: %w", dest, err)
	}

	err = stageEntries(root, from, dest, entries)

	return errors.Join(err, root.Close())
}

func stageEntries(root *os.Root, from, dest string, entries []os.DirEntry) error {
	for _, entry := range entries {
		if skipped(entry.Name()) {
			continue
		}

		src, dst := filepath.Join(from, entry.Name()), filepath.Join(dest, entry.Name())
		if entry.IsDir() {
			err := root.Mkdir(entry.Name(), dirMode)
			if err != nil {
				return fmt.Errorf("make %s: %w", dst, err)
			}

			err = stage(src, dst)
			if err != nil {
				return err
			}

			continue
		}

		data, err := os.ReadFile(filepath.Clean(src))
		if err != nil {
			return fmt.Errorf("read %s: %w", src, err)
		}

		err = root.WriteFile(entry.Name(), data, fileMode)
		if err != nil {
			return fmt.Errorf("write %s: %w", dst, err)
		}
	}

	return nil
}

func pack(dir string) ([]byte, error) {
	var buf bytes.Buffer

	err := archive.Write(&buf, os.DirFS(dir))
	if err != nil {
		return nil, fmt.Errorf("pack %s: %w", dir, err)
	}

	return buf.Bytes(), nil
}

func readMeta(dir string) (meta, error) {
	var info meta

	raw, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "package.json")))
	if err != nil {
		return info, fmt.Errorf("read package.json: %w", err)
	}

	err = json.Unmarshal(raw, &info)
	if err != nil {
		return info, fmt.Errorf("parse package.json: %w", err)
	}

	return info, nil
}

func encodeManifest(info *meta, toolchain string, source []byte) ([]byte, error) {
	man := manifest.Manifest{
		Name:        info.Name,
		Version:     info.Version,
		Description: info.Description,
		Keywords:    info.Keywords,
		License:     info.License,
		Toolchain:   toolchain,
		Deps:        info.Deps,
		Files: []manifest.File{
			{Role: "source", Hash: manifest.Hash(source), Size: int64(len(source))},
		},
		CacheKey: "",
	}

	key, code := manifest.CacheKey(man)
	if code != "" {
		return nil, fmt.Errorf("cache key: %w", code)
	}

	man.CacheKey = key

	text, err := manifest.Encode(man)
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}

	return text, nil
}

func build(dir, toolchain, out, stagedir string) error {
	info, err := readMeta(dir)
	if err != nil {
		return err
	}

	err = stage(dir, stagedir)
	if err != nil {
		return err
	}

	source, err := pack(stagedir)
	if err != nil {
		return err
	}

	text, err := encodeManifest(&info, toolchain, source)
	if err != nil {
		return err
	}

	err = os.WriteFile(filepath.Join(stagedir, "rattlery.json"), text, fileMode)
	if err != nil {
		return fmt.Errorf("write staged manifest: %w", err)
	}

	err = os.WriteFile(filepath.Join(dir, "rattlery.json"), text, fileMode)
	if err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	final, err := pack(stagedir)
	if err != nil {
		return err
	}

	name := filepath.Join(out, fmt.Sprintf("%s-%s.tar", filepath.Base(dir), info.Version))

	err = os.WriteFile(name, final, fileMode)
	if err != nil {
		return fmt.Errorf("write archive: %w", err)
	}

	_, err = fmt.Fprintln(os.Stdout, name, manifest.Hash(final), "manifest", manifest.Hash(text))
	if err != nil {
		return fmt.Errorf("print result: %w", err)
	}

	return nil
}

func run() error {
	flags := flag.NewFlagSet("mkpkg", flag.ContinueOnError)
	dir := flags.String("dir", "", "package folder")
	toolchain := flags.String("toolchain", "", "toolchain hash, sha256:<hex>")
	out := flags.String("out", ".", "folder for the archive")

	err := flags.Parse(os.Args[1:])
	if err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	stagedir, err := os.MkdirTemp("", "mkpkg")
	if err != nil {
		return fmt.Errorf("make staging folder: %w", err)
	}

	err = build(*dir, *toolchain, *out, stagedir)

	return errors.Join(err, os.RemoveAll(stagedir))
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("mkpkg: ")

	err := run()
	if err != nil {
		log.Fatal(err)
	}
}
