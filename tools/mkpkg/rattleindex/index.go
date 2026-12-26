// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/rattlery/core/manifest"
)

const (
	dirMode  = 0o750
	fileMode = 0o600

	// The GitHub organisation, as the one owner of every package file.
	ownerLogin = "rattlery"
	ownerID    = 371225965

	// The names the validator of the index reserves, and the crates of Rattle's own library.
	yankRecord = "yank"

	reserved = "access\nalloc\nantt\narena\nbump\ncargo\ncore\nglobal\ngpu\nheap\nos\nrattle\nstd\n"
)

var (
	errRefused = errors.New("refused")
	versions   = regexp.MustCompile(`^(0|[1-9]\d*)(\.(0|[1-9]\d*)){2}$`)
)

type index struct {
	names             map[string]string
	fetch             func(context.Context, string) ([]byte, error)
	out, base, source string
}

type release struct {
	Vers   string `json:"vers"`
	Sha256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Index  int    `json:"index"`
	Yanked bool   `json:"yanked"`
}

type owner struct { //nolint:govet // the field order is the key order of the written line
	ID    int    `json:"id"`
	Login string `json:"login"`
}

type owners struct {
	T      string  `json:"t"`
	Github []owner `json:"github"`
}

type version struct { //nolint:govet // the field order is the key order of the written line
	T           string   `json:"t"`
	Vers        string   `json:"vers"`
	URL         string   `json:"url"`
	Sha256      string   `json:"sha256"`
	Size        int      `json:"size"`
	Crates      []string `json:"crates"`
	Requires    nothing  `json:"requires"`
	Description string   `json:"description"`
	License     string   `json:"license"`
	Repository  string   `json:"repository"`
}

type nothing struct{}

type yank struct {
	T      string `json:"t"`
	Vers   string `json:"vers"`
	Reason string `json:"reason"`
}

type listed struct {
	descriptions map[string]string
	yanked       map[string]bool
	data         []byte
}

type found struct { //nolint:govet // the field order is the key order of the written file
	Name        string `json:"name"`
	Version     string `json:"version"`
	Yanked      bool   `json:"yanked"`
	Description string `json:"description"`
}

func line(value any) ([]byte, error) {
	var buf bytes.Buffer

	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(value)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return buf.Bytes(), nil
}

func (ix *index) write(name string, data []byte) error {
	file := filepath.Join(ix.out, filepath.FromSlash(name))

	err := os.MkdirAll(filepath.Dir(file), dirMode)
	if err != nil {
		return fmt.Errorf("make folder of %s: %w", name, err)
	}

	err = os.WriteFile(file, data, fileMode)
	if err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}

func packageFile(short string) string {
	return path.Join("packages", short[:2], short+".json")
}

func (ix *index) read(short string) (listed, error) {
	list := listed{descriptions: map[string]string{}, yanked: map[string]bool{}, data: nil}

	data, err := os.ReadFile(
		filepath.Clean(filepath.Join(ix.out, filepath.FromSlash(packageFile(short)))),
	)
	if errors.Is(err, fs.ErrNotExist) {
		return list, nil
	}

	if err != nil {
		return list, fmt.Errorf("read %s: %w", short, err)
	}

	list.data = data

	for text := range bytes.Lines(data) {
		var record struct {
			T           string `json:"t"`
			Vers        string `json:"vers"`
			Description string `json:"description"`
		}

		err = json.Unmarshal(text, &record)
		if err != nil {
			return list, fmt.Errorf("parse %s: %w", short, err)
		}

		switch record.T {
		case "version":
			list.descriptions[record.Vers] = record.Description
		case yankRecord, "unyank":
			list.yanked[record.Vers] = record.T == yankRecord
		default:
		}
	}

	return list, nil
}

func (l *listed) newest() (string, bool) {
	all := slices.SortedFunc(maps.Keys(l.descriptions), manifest.CompareVersions)
	for _, vers := range slices.Backward(all) {
		if !l.yanked[vers] {
			return vers, false
		}
	}

	if len(all) == 0 {
		return "", false
	}

	return all[len(all)-1], true
}

func (ix *index) releases(ctx context.Context, name string) ([]release, error) {
	data, err := ix.fetch(ctx, ix.source+"/index/"+name)
	if err != nil {
		return nil, err
	}

	var all []release

	for text := range bytes.Lines(data) {
		var row release

		err = json.Unmarshal(text, &row)
		if err != nil {
			return nil, fmt.Errorf("parse the versions of %s: %w", name, err)
		}

		all = append(all, row)
	}

	return all, nil
}

func (ix *index) add(ctx context.Context, name, short string) (int, error) {
	list, err := ix.read(short)
	if err != nil {
		return 0, err
	}

	all, err := ix.releases(ctx, name)
	if err != nil {
		return 0, err
	}

	lines, best, err := list.changes(all)
	if err != nil {
		return 0, err
	}

	added := 0

	newest, _ := list.newest()
	if best.Vers != "" && (newest == "" || manifest.CompareVersions(best.Vers, newest) > 0) {
		record, recordErr := ix.convert(ctx, name, short, &best)
		if recordErr != nil {
			return 0, fmt.Errorf("%s %s: %w", name, best.Vers, recordErr)
		}

		lines, added = append(lines, record...), 1
	}

	if len(lines) == 0 {
		return 0, nil
	}

	return added, ix.extend(short, list.data, lines)
}

func (ix *index) extend(short string, data, lines []byte) error {
	if len(data) == 0 {
		first, err := line(
			owners{T: "owners", Github: []owner{{ID: ownerID, Login: ownerLogin}}},
		)
		if err != nil {
			return err
		}

		data = first
	}

	return ix.write(packageFile(short), append(data, lines...))
}

func (l *listed) changes(all []release) ([]byte, release, error) {
	var (
		best  release
		lines []byte
	)

	for _, row := range all {
		_, known := l.descriptions[row.Vers]
		if known && row.Yanked && !l.yanked[row.Vers] {
			text, lineErr := line(yank{T: yankRecord, Vers: row.Vers, Reason: "yanked on Rattlery"})
			if lineErr != nil {
				return nil, best, lineErr
			}

			lines = append(lines, text...)
			l.yanked[row.Vers] = true
		}

		if !row.Yanked && versions.MatchString(row.Vers) &&
			(best.Vers == "" || manifest.CompareVersions(row.Vers, best.Vers) > 0) {
			best = row
		}
	}

	return lines, best, nil
}

func (ix *index) convert(ctx context.Context, name, short string, from *release) ([]byte, error) {
	tarball, err := ix.fetch(ctx, ix.source+"/a/"+from.Sha256)
	if err != nil {
		return nil, err
	}

	packed, err := translate(tarball, name, short, from)
	if err != nil {
		return nil, err
	}

	owner := path.Base(path.Dir(name))
	file := path.Join("archives", owner, short+"-"+from.Vers+".zip")

	err = ix.write(file, packed.zip)
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(packed.zip)

	return line(version{
		T:           "version",
		Vers:        from.Vers,
		URL:         ix.base + file,
		Sha256:      hex.EncodeToString(sum[:]),
		Size:        len(packed.zip),
		Crates:      []string{packed.crate},
		Requires:    struct{}{},
		Description: packed.description,
		License:     packed.meta.License,
		Repository:  "https://github.com/" + owner + "/seeds/tree/main/" + path.Base(name),
	})
}

func (ix *index) search() error {
	entries := []found{}

	for _, short := range slices.Sorted(maps.Values(ix.names)) {
		list, err := ix.read(short)
		if err != nil {
			return err
		}

		vers, yanked := list.newest()
		if vers != "" {
			entries = append(
				entries,
				found{
					Name:        short,
					Version:     vers,
					Yanked:      yanked,
					Description: list.descriptions[vers],
				},
			)
		}
	}

	text, err := line(entries)
	if err != nil {
		return err
	}

	return ix.write("search.json", text)
}

func update(ctx context.Context, target *index) (int, error) {
	address, err := url.Parse(target.base)
	if err != nil || address.Scheme != "https" || !strings.HasSuffix(target.base, "/") ||
		target.out == "" {
		return 0, fmt.Errorf(
			"%w: give -out and a -base that is https and ends in a slash",
			errRefused,
		)
	}

	total := 0

	for _, name := range slices.Sorted(maps.Keys(target.names)) {
		added, addErr := target.add(ctx, name, target.names[name])
		if addErr != nil {
			return total, addErr
		}

		total += added
	}

	for _, file := range [][2]string{
		{"config.json", "{\"schema\":1}\n"}, {"hosts.txt", address.Host + "\n"}, {"reserved.txt", reserved},
	} {
		err = target.write(file[0], []byte(file[1]))
		if err != nil {
			return total, err
		}
	}

	return total, target.search()
}
