// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/rattlery/core/archive"
	"github.com/rattlery/core/manifest"
)

const (
	buildFile  = "BUILD.bazel"
	zipVersion = 20
	// The version of the rule in README.md that makes a zip.
	rule = "1"
	// A package's page never moves, and a NOTICE can never change.
	pageAddress = "https://rattlery.dev/packages/"
	// The longest description a line of the index may have.
	mostText = 280
)

type translated struct {
	crate, description string
	zip                []byte
	meta               manifest.Manifest
}

type crate struct {
	Path string   `json:"path"`
	Deps []string `json:"deps"`
}

type rattle struct { //nolint:govet // the field order is the key order of the written file
	Name    string           `json:"name"`
	Version string           `json:"version"`
	Crates  map[string]crate `json:"crates"`
}

// The index has only the short name, so every description names the full one.
func describe(description, name string) string {
	return description + " (" + name + ")"
}

func refuse(why string) error {
	return fmt.Errorf("%w: %s", errRefused, why)
}

func unpack(tarball []byte, from *release) (map[string][]byte, error) {
	temp, err := os.MkdirTemp("", "rattleindex")
	if err != nil {
		return nil, fmt.Errorf("make folder: %w", err)
	}

	files, err := extract(tarball, from, filepath.Join(temp, "package"))

	return files, errors.Join(err, os.RemoveAll(temp))
}

func extract(tarball []byte, from *release, into string) (map[string][]byte, error) {
	_, err := archive.Extract(
		bytes.NewReader(tarball),
		int64(len(tarball)),
		"sha256:"+from.Sha256,
		into,
	)
	if err != nil {
		return nil, fmt.Errorf("unpack: %w", err)
	}

	files := map[string][]byte{}
	tree := os.DirFS(into)

	err = fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}

		data, readErr := fs.ReadFile(tree, name)
		files[name] = data

		if readErr != nil {
			return fmt.Errorf("read %s: %w", name, readErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the unpacked files: %w", err)
	}

	return files, nil
}

// Only the plain form of a library with one test translates, so that no build setting is ever dropped.
func buildRule(name string) *regexp.Regexp {
	quoted := regexp.QuoteMeta(name)

	return regexp.MustCompile(
		`^load\("@rattle//bazel:rules\.bzl", "rattle_library"(, "rattle_test")?\) ` +
			`rattle_library\( name = "` + quoted + `", deps = \["@rattle//library/std"\], \)` +
			`( rattle_test\( name = "` + quoted + `_test", size = "small", crate = ":` + quoted + `", \))?$`,
	)
}

func plain(build []byte) string {
	var words []string

	for text := range strings.Lines(string(build)) {
		if !strings.HasPrefix(strings.TrimSpace(text), "#") {
			words = append(words, strings.Fields(text)...)
		}
	}

	return strings.Join(words, " ")
}

func bazelFile(name string) bool {
	switch strings.ToLower(path.Base(name)) {
	case "build", "build.bazel", "module.bazel", "repo.bazel", "workspace", "workspace.bazel":
		return true
	default:
		return strings.HasSuffix(strings.ToLower(name), ".bzl")
	}
}

func check(files map[string][]byte, name, vers string) (manifest.Manifest, error) {
	meta, code := manifest.Parse(files["rattlery.json"])
	if code != "" {
		return meta, fmt.Errorf("%w: rattlery.json: %w", errRefused, code)
	}

	err := checkManifest(&meta, name, vers)
	if err != nil {
		return meta, err
	}

	return meta, checkFiles(files, name)
}

func checkManifest(meta *manifest.Manifest, name, vers string) error {
	switch {
	case meta.Name != name && "github.com/"+meta.Name != name, meta.Version != vers:
		return refuse("rattlery.json names another package or version")
	case len(meta.Deps) != 0:
		return refuse("it needs other packages")
	case meta.Description == "" || len([]rune(describe(meta.Description, name))) > mostText:
		return refuse("its description is empty or too long")
	}

	return nil
}

func checkFiles(files map[string][]byte, name string) error {
	switch {
	case !buildRule(strings.ReplaceAll(path.Base(name), "-", "_")).MatchString(plain(files[buildFile])):
		return refuse(
			buildFile + " is not one plain library and its test, named after the package",
		)
	case files["src/lib.rt"] == nil && files["src/lib.rs"] == nil:
		return refuse("it has no src/lib.rt or src/lib.rs")
	case files["Rattle.json"] != nil || files["NOTICE"] != nil:
		return refuse("it already has a Rattle.json or a NOTICE")
	}

	for file := range files {
		if file != buildFile && bazelFile(file) {
			return refuse("it has a second Bazel file, " + file)
		}
	}

	return nil
}

// NOTICE holds only what the signed archive gives, so that anyone can rebuild the zip from it.
func notice(name string, from *release) []byte {
	return []byte(
		"This zip was made by Rattlery's rule " + rule + " from its signed archive of " + name + " " + from.Vers + ",\n" +
			"sha256 " + from.Sha256 + ".\n\n" +
			"Rule " + rule + " adds Rattle.json and this file and leaves BUILD.bazel out, " +
			"so that cargo rattle can read the package.\n" +
			"The package's page is " + pageAddress + name + "\n\n" +
			"What differs from that archive:\n" +
			"- Rattle.json is added.\n" +
			"- NOTICE, this file, is added.\n" +
			"- BUILD.bazel is left out.\n\n" +
			"No other file is changed. The zip itself is not signed by the author and is not in the Rattlery log.\n\n" +
			"To make this zip again from that archive: every entry is its top folder and its path, stored and not\n" +
			"compressed, in byte order of path. There are no folder entries, times, attributes, extra fields,\n" +
			"comments or data descriptors, and the creator and reader versions are 20.\n",
	)
}

// Files are stored, not compressed, so that no later Go release can change the bytes.
func zipped(folder string, files map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer

	writer := zip.NewWriter(&buf)

	for _, name := range slices.Sorted(maps.Keys(files)) {
		data := files[name]

		header := new(zip.FileHeader)
		header.Name, header.Method = folder+"/"+name, zip.Store
		header.CreatorVersion, header.ReaderVersion = zipVersion, zipVersion
		header.CRC32 = crc32.ChecksumIEEE(data)
		header.CompressedSize64, header.UncompressedSize64 = uint64(len(data)), uint64(len(data))

		entry, err := writer.CreateRaw(header)
		if err != nil {
			return nil, fmt.Errorf("zip %s: %w", name, err)
		}

		_, err = entry.Write(data)
		if err != nil {
			return nil, fmt.Errorf("zip %s: %w", name, err)
		}
	}

	err := writer.Close()
	if err != nil {
		return nil, fmt.Errorf("close zip: %w", err)
	}

	return buf.Bytes(), nil
}

func translate(tarball []byte, name, short string, from *release) (translated, error) {
	var none translated

	files, err := unpack(tarball, from)
	if err != nil {
		return none, err
	}

	meta, err := check(files, name, from.Vers)
	if err != nil {
		return none, err
	}

	// The sources name their own crate, so it keeps the folder's name under any package name.
	library := strings.ReplaceAll(path.Base(name), "-", "_")

	text, err := line(
		rattle{
			Name:    short,
			Version: from.Vers,
			Crates:  map[string]crate{library: {Path: ".", Deps: []string{"std"}}},
		},
	)
	if err != nil {
		return none, err
	}

	delete(files, buildFile)
	files["Rattle.json"], files["NOTICE"] = text, notice(name, from)

	packed, err := zipped(short+"-"+from.Vers, files)
	if err != nil {
		return none, err
	}

	return translated{
		crate:       library,
		description: describe(meta.Description, name),
		zip:         packed,
		meta:        meta,
	}, nil
}
