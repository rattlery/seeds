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
	"strconv"
	"strings"
	"unicode"

	"github.com/rattlery/core/manifest"
)

const (
	dirMode  = 0o750
	fileMode = 0o600

	// The GitHub organisation, as the one owner of every package file.
	ownerLogin = "rattlery"
	ownerID    = 371225965

	// The repository that publishes every listed library, and its GitHub id.
	sourceRepo   = "rattlery/seeds"
	sourceRepoID = 1504701432

	yankRecord   = "yank"
	unyankRecord = "unyank"

	// cargo rattle's maintainer asks to keep where a package comes from out of live indexes until a release reads it.
	withOrigin = false

	// The names that the RFC of the index reserves.
	reserved = "access\nalloc\nantt\ncargo\ncore\nglobal\nheap\nos\nrattle\nstd\n"
)

var (
	errRefused = errors.New("refused")
	errMissing = errors.New("not there")
	versions   = regexp.MustCompile(`^(0|[1-9]\d*)(\.(0|[1-9]\d*)){2}$`)
	commits    = regexp.MustCompile(`^[0-9a-f]{40}$`)
	listNames  = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,63}$`)
	// The characters that the index validator takes in no text.
	unfit = regexp.MustCompile(
		`[\x00-\x1f\x7f-\x{a0}\x{ad}\x{34f}\x{61c}\x{115f}\x{1160}\x{1680}\x{17b4}\x{17b5}\x{180b}-\x{180f}` +
			`\x{2000}-\x{200f}\x{2028}-\x{202f}\x{205f}-\x{206f}\x{2800}\x{3000}\x{3164}\x{fe00}-\x{fe0f}\x{feff}` +
			`\x{ffa0}\x{fff9}-\x{fffb}\x{e000}-\x{f8ff}\x{e0000}-\x{e01ef}\x{f0000}-\x{10ffff}]`,
	)
)

type index struct {
	names             map[string]string
	fetch             func(context.Context, string) ([]byte, error)
	out, base, source string
	first             bool
}

type release struct { //nolint:govet // the order is the hub's
	Vers   string `json:"vers"`
	Sha256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Index  int    `json:"index"`
	Yanked bool   `json:"yanked"`
	Reason string `json:"yank_reason"` //nolint:tagliatelle // the key is the hub's
}

type owner struct { //nolint:govet // the field order is the key order of the written line
	ID    int    `json:"id"`
	Login string `json:"login"`
}

type owners struct {
	T      string  `json:"t"`
	Github []owner `json:"github"`
}

// What the hub's log says about who published a version.
type logged struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Sha256    string `json:"sha256"`
	Publisher ciRun  `json:"publisher"`
}

type ciRun struct {
	CI  string `json:"ci"`
	Sha string `json:"sha"`
}

type version struct { //nolint:govet // the field order is the key order of the written line
	T           string   `json:"t"`
	Vers        string   `json:"vers"`
	From        string   `json:"from,omitempty"`
	Commit      string   `json:"commit,omitempty"`
	Folder      string   `json:"folder,omitempty"`
	RepoID      int      `json:"repository_id,omitempty"` //nolint:tagliatelle // the key is the index format's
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

type unyank struct {
	T    string `json:"t"`
	Vers string `json:"vers"`
}

type listed struct {
	descriptions map[string]string
	addresses    map[string]string
	yanked       map[string]bool
	data         []byte
}

type found struct { //nolint:govet // the field order is the key order of the written file
	Name        string `json:"name"`
	Version     string `json:"version"`
	Yanked      bool   `json:"yanked"`
	Description string `json:"description"`
	From        string `json:"from,omitempty"`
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
	list := listed{
		descriptions: map[string]string{},
		addresses:    map[string]string{},
		yanked:       map[string]bool{},
		data:         nil,
	}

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
			From        string `json:"from"`
		}

		err = json.Unmarshal(text, &record)
		if err != nil {
			return list, fmt.Errorf("parse %s: %w", short, err)
		}

		switch record.T {
		case "version":
			list.descriptions[record.Vers] = record.Description
			list.addresses[record.Vers] = record.From
		case yankRecord, unyankRecord:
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

	var failed error

	added := 0

	if list.wants(best.Vers) {
		record, recordErr := ix.convert(ctx, name, short, &best)
		if recordErr != nil {
			failed = fmt.Errorf("%s: %w", best.Vers, recordErr)
		} else {
			lines, added = append(lines, record...), 1
		}
	}

	// A yank is written even when the version that should follow it can't be.
	if len(lines) == 0 {
		return 0, failed
	}

	err = ix.extend(short, list.data, lines)
	if err != nil {
		return 0, errors.Join(failed, err)
	}

	return added, failed
}

// A version is listed once, when it is newer than every good one or no listed one is good.
func (l *listed) wants(vers string) bool {
	if _, known := l.descriptions[vers]; known || vers == "" {
		return false
	}

	newest, yanked := l.newest()

	return newest == "" || yanked || manifest.CompareVersions(vers, newest) > 0
}

func reason(text string) string {
	clean := strings.Map(func(char rune) rune {
		if !unicode.IsGraphic(char) || unfit.MatchString(string(char)) {
			return ' '
		}

		return char
	}, text)

	runes := []rune(strings.TrimSpace(clean))
	if len(runes) == 0 {
		return "yanked on Rattlery"
	}

	return strings.TrimSpace(string(runes[:min(len(runes), mostText)]))
}

func (l *listed) mark(row *release) ([]byte, error) {
	if _, known := l.descriptions[row.Vers]; !known || row.Yanked == l.yanked[row.Vers] {
		return nil, nil
	}

	l.yanked[row.Vers] = row.Yanked
	if !row.Yanked {
		return line(unyank{T: unyankRecord, Vers: row.Vers})
	}

	return line(yank{T: yankRecord, Vers: row.Vers, Reason: reason(row.Reason)})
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
		text, err := l.mark(&row)
		if err != nil {
			return nil, best, err
		}

		lines = append(lines, text...)

		if !row.Yanked && versions.MatchString(row.Vers) &&
			(best.Vers == "" || manifest.CompareVersions(row.Vers, best.Vers) > 0) {
			best = row
		}
	}

	return lines, best, nil
}

func (ix *index) commit(ctx context.Context, name string, from *release) (string, error) {
	data, err := ix.fetch(ctx, ix.source+"/log/entries/"+strconv.Itoa(from.Index))
	if err != nil {
		return "", err
	}

	var entry logged

	err = json.NewDecoder(bytes.NewReader(data)).Decode(&entry)
	if err != nil {
		return "", fmt.Errorf("parse log entry %d: %w", from.Index, err)
	}

	if entry.Kind != "publish" || entry.Name != name || entry.Version != from.Vers ||
		entry.Sha256 != from.Sha256 || entry.Publisher.CI != sourceRepo ||
		!commits.MatchString(entry.Publisher.Sha) {
		return "", refuse(
			"log entry " + strconv.Itoa(
				from.Index,
			) + " does not show " + sourceRepo + " publishing it",
		)
	}

	return entry.Publisher.Sha, nil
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

	commit, err := ix.commit(ctx, name, from)
	if err != nil {
		return nil, err
	}

	owner, folder := path.Base(path.Dir(name)), path.Base(name)
	file := path.Join("archives", owner, short+"-"+from.Vers+".zip")

	err = ix.write(file, packed.zip)
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(packed.zip)

	record := version{
		T:           "version",
		Vers:        from.Vers,
		From:        "",
		Commit:      "",
		Folder:      "",
		RepoID:      0,
		URL:         ix.base + file,
		Sha256:      hex.EncodeToString(sum[:]),
		Size:        len(packed.zip),
		Crates:      []string{packed.crate},
		Requires:    struct{}{},
		Description: packed.description,
		License:     packed.meta.License,
		Repository:  "https://github.com/" + sourceRepo + "/tree/main/" + folder,
	}
	if withOrigin {
		record.From = "github.com/" + sourceRepo + "/" + folder
		record.Commit, record.Folder, record.RepoID = commit, folder, sourceRepoID
	}

	return line(record)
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
					From:        list.addresses[vers],
				},
			)
		}
	}

	text, err := line(entries)
	if err != nil {
		return err
	}

	err = ix.write("search.json", text)
	if err != nil {
		return err
	}

	return ix.page(entries)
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

	err = target.covers(ctx)
	if err != nil {
		return 0, err
	}

	total := 0

	var skipped []error

	for _, name := range slices.Sorted(maps.Keys(target.names)) {
		added, addErr := target.add(ctx, name, target.names[name])
		if addErr != nil {
			skipped = append(skipped, fmt.Errorf("skipped %s: %w", name, addErr))
		}

		total += added
	}

	for _, file := range [][2]string{
		{"config.json", "{\"schema\":1}\n"}, {"hosts.txt", address.Host + "\n"}, {"reserved.txt", reserved},
	} {
		err = target.write(file[0], []byte(file[1]))
		if err != nil {
			return total, errors.Join(append(skipped, err)...)
		}
	}

	return total, errors.Join(append(skipped, target.search())...)
}

// The names that the served index lists, and those that this run may list.
func (ix *index) served(ctx context.Context) ([]string, error) {
	names := slices.Collect(maps.Values(ix.names))

	data, err := ix.fetch(ctx, ix.base+"search.json")
	if errors.Is(err, errMissing) {
		if ix.first {
			return names, nil
		}

		return nil, refuse(
			"no index is served at " + ix.base + ": give -first for the very first run",
		)
	}

	if err != nil {
		return nil, err
	}

	var entries []found

	err = json.Unmarshal(data, &entries)
	if err != nil {
		return nil, fmt.Errorf("parse the served search.json: %w", err)
	}

	for _, entry := range entries {
		if !listNames.MatchString(entry.Name) {
			return nil, refuse("the served search.json has a name that is none")
		}

		names = append(names, entry.Name)
	}

	return names, nil
}

// A served line can never go away, so the folder has to begin every served package file.
func (ix *index) covers(ctx context.Context) error {
	names, err := ix.served(ctx)
	if err != nil {
		return err
	}

	slices.Sort(names)

	for _, short := range slices.Compact(names) {
		data, fetchErr := ix.fetch(ctx, ix.base+packageFile(short))
		if errors.Is(fetchErr, errMissing) {
			continue
		}

		if fetchErr != nil {
			return fetchErr
		}

		list, readErr := ix.read(short)
		if readErr != nil {
			return readErr
		}

		if !bytes.HasPrefix(list.data, data) {
			return refuse(
				ix.out + " lacks lines of the served " + packageFile(
					short,
				) + ": run over a copy of the served folder",
			)
		}
	}

	return nil
}
