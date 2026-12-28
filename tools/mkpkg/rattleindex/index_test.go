// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/rattlery/core/archive"
	"github.com/rattlery/core/manifest"
)

const (
	full     = "github.com/rattlery/hex"
	listBase = "https://files.example.com/i/"
	hubBase  = "https://hub.example.com"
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
	files     map[string][]byte
	publisher string
	served    string
	rows      []release
}

func (h *hub) fetch(_ context.Context, address string) ([]byte, error) {
	if _, number, ok := strings.Cut(address, "/log/entries/"); ok {
		return h.logged(number)
	}

	if name, ok := strings.CutPrefix(address, listBase); ok {
		return h.listed(name)
	}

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

func (h *hub) listed(name string) ([]byte, error) {
	if h.served == "" {
		return nil, errMissing
	}

	data, err := os.ReadFile(filepath.Clean(filepath.Join(h.served, name)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errMissing
	}

	if err != nil {
		return nil, fmt.Errorf("serve %s: %w", name, err)
	}

	return data, nil
}

func (h *hub) logged(number string) ([]byte, error) {
	at, err := strconv.Atoi(number)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	row := h.rows[at]

	return fmt.Appendf(
		nil,
		`{"kind":"publish","name":%q,"publisher":{"ci":%q,"sha":%q},"sha256":%q,"version":%q}`+"\nseal\n",
		full,
		h.publisher,
		strings.Repeat("c", 40),
		row.Sha256,
		row.Vers,
	), nil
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
		release{
			Vers:   vers,
			Sha256: sum,
			Size:   int64(buf.Len()),
			Index:  len(h.rows),
			Yanked: false,
			Reason: "",
		},
	)
}

func (h *hub) run(t *testing.T, out string) (int, error) {
	t.Helper()

	return update(t.Context(), &index{
		out: out, base: listBase, source: hubBase,
		names: map[string]string{full: "rattlery__hex"}, fetch: h.fetch, first: h.served == "",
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

	site := &hub{files: map[string][]byte{}, publisher: sourceRepo, served: "", rows: nil}
	site.publish(t, "0.1.0", plainBld)

	out, again := t.TempDir(), t.TempDir()
	for _, folder := range []string{out, again} {
		added, err := site.run(t, folder)
		if err != nil || added != 1 {
			t.Fatal(added, err)
		}
	}

	const file, packed = "packages/ra/" + namePrefix + "hex.json", "archives/rattlery/" + namePrefix + "hex-0.1.0.zip"

	for _, name := range []string{file, packed, "search.json", pageFile} {
		if !bytes.Equal(contents(t, out, name), contents(t, again, name)) {
			t.Error("two runs differ in", name)
		}
	}

	pinned(t, out, file)

	address := []byte(`"from":"github.com/rattlery/seeds/hex"`)
	if !bytes.Contains(contents(t, out, "search.json"), address) {
		t.Error("search.json gives no address to add the package by")
	}

	site.appends(t, out, file, packed)
}

// A listed version can never change, so another Go or another edit must give these very bytes.
func pinned(t *testing.T, out, file string) {
	t.Helper()

	const want = `{"t":"owners","github":[{"id":371225965,"login":"rattlery"}]}
{"t":"version","vers":"0.1.0","from":"github.com/rattlery/seeds/hex",` +
		`"commit":"cccccccccccccccccccccccccccccccccccccccc","folder":"hex","repository_id":1504701432,` +
		`"url":"https://files.example.com/i/archives/rattlery/` + namePrefix + `hex-0.1.0.zip",` +
		`"sha256":"a75de456f97e9daad49906ce0a93eca0df76277ffdd4037c47a3e2a4ed325c97","size":1921,` +
		`"crates":["hex"],"requires":{},"description":"Hex (github.com/rattlery/hex)","license":"Apache-2.0",` +
		`"repository":"https://github.com/rattlery/seeds/tree/main/hex"}
`

	if got := string(contents(t, out, file)); got != want {
		t.Errorf("the listed lines changed:\n%s", got)
	}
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
		site := &hub{files: map[string][]byte{}, publisher: sourceRepo, served: "", rows: nil}
		site.publish(t, "0.1.0", build)

		_, err := site.run(t, t.TempDir())
		if !errors.Is(err, errRefused) {
			t.Error("not refused:", build, err)
		}
	}
}

func TestIndexNeedsTheCommitFromTheLog(t *testing.T) {
	t.Parallel()

	site := &hub{files: map[string][]byte{}, publisher: "someone/else", served: "", rows: nil}
	site.publish(t, "0.1.0", plainBld)

	_, err := site.run(t, t.TempDir())
	if !errors.Is(err, errRefused) {
		t.Error("listed without a commit of rattlery/seeds:", err)
	}
}

func newHub() *hub {
	return &hub{files: map[string][]byte{}, publisher: sourceRepo, served: "", rows: nil}
}

// The record types and versions of the package file, after the owners.
func (h *hub) records(t *testing.T, out string, added int) string {
	t.Helper()

	got, err := h.run(t, out)
	if err != nil || got != added {
		t.Fatal(got, err)
	}

	var all []string

	for text := range bytes.Lines(contents(t, out, "packages/ra/"+namePrefix+"hex.json")) {
		var record struct {
			T    string `json:"t"`
			Vers string `json:"vers"`
		}

		err = json.Unmarshal(text, &record)
		if err != nil {
			t.Fatal(err)
		}

		all = append(all, strings.TrimSpace(record.T+" "+record.Vers))
	}

	return strings.Join(all[1:], ", ")
}

func TestIndexUnyanksAndNeverListsAVersionTwice(t *testing.T) {
	t.Parallel()

	site, out := newHub(), t.TempDir()
	site.publish(t, "0.1.0", plainBld)
	site.records(t, out, 1)
	site.publish(t, "0.2.0", plainBld)
	site.records(t, out, 1)
	site.rows[1].Yanked = true
	site.records(t, out, 0)
	site.rows[1].Yanked = false

	const want = "version 0.1.0, version 0.2.0, yank 0.2.0, unyank 0.2.0"
	if got := site.records(t, out, 0); got != want {
		t.Error(got)
	}
}

func TestIndexListsAGoodVersionWhenTheListedOneIsYanked(t *testing.T) {
	t.Parallel()

	site, out := newHub(), t.TempDir()
	site.publish(t, "0.1.0", plainBld)
	site.publish(t, "0.2.0", plainBld)
	site.records(t, out, 1)
	site.rows[1].Yanked, site.rows[1].Reason = true, "wrong\n\tproof "

	const want = "version 0.2.0, yank 0.2.0, version 0.1.0"
	if got := site.records(t, out, 1); got != want {
		t.Error(got)
	}

	if !bytes.Contains(
		contents(t, out, "packages/ra/"+namePrefix+"hex.json"),
		[]byte(`"reason":"wrong  proof"`),
	) {
		t.Error("the reason is not carried")
	}

	if !bytes.Contains(
		contents(t, out, "search.json"),
		[]byte(`"version":"0.1.0","yanked":false`),
	) {
		t.Error("no good version to find")
	}
}

func TestIndexSkipsOnlyThePackageThatFails(t *testing.T) {
	t.Parallel()

	const broken = "github.com/rattlery/aaa"

	site, out := newHub(), t.TempDir()
	site.publish(t, "0.1.0", plainBld)
	site.files["aaa"] = []byte("not json")

	added, err := update(t.Context(), &index{
		out: out, base: listBase, source: hubBase, first: true, fetch: site.fetch,
		names: map[string]string{broken: namePrefix + "aaa", full: namePrefix + "hex"},
	})
	if added != 1 || err == nil || !strings.Contains(err.Error(), "skipped "+broken) {
		t.Fatal(added, err)
	}

	contents(t, out, "config.json")
	contents(t, out, "search.json")
}

func TestIndexStopsBeforeItDropsAServedLine(t *testing.T) {
	t.Parallel()

	site, served, empty := newHub(), t.TempDir(), t.TempDir()
	site.publish(t, "0.1.0", plainBld)
	site.records(t, served, 1)
	site.publish(t, "0.2.0", plainBld)

	site.served = served
	_, stale := site.run(t, empty)

	site.served = empty
	_, unflagged := update(t.Context(), &index{
		out:    empty,
		base:   listBase,
		source: hubBase,
		first:  false,
		fetch:  site.fetch,
		names:  map[string]string{full: namePrefix + "hex"},
	})

	written, err := os.ReadDir(empty)
	if !errors.Is(stale, errRefused) || !errors.Is(unflagged, errRefused) || err != nil ||
		len(written) != 0 {
		t.Error(stale, unflagged, written, err)
	}
}
