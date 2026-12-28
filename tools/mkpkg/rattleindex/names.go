// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import "path"

// The one setting for the names in the index. A name there is this and then the last part of the full name.
const namePrefix = "rattlery__"

func indexNames() map[string]string {
	names := map[string]string{}

	for _, folder := range []string{
		"adler32",
		"ascii",
		"base32",
		"base64",
		"binary-heap",
		"bit-math",
		"bitset",
		"case-convert",
		"checked-math",
		"crc16",
		"crc32",
		"csv",
		"duration",
		"fixed-point",
		"fixed-vec",
		"fnv",
		"glob",
		"hex",
		"human-size",
		"ini",
		"ipv4",
		"json",
		"levenshtein",
		"luhn",
		"murmur3",
		"percent-encoding",
		"ring-buffer",
		"semver",
		"sha1",
		"sha256",
		"slug",
		"sorted-map",
		"union-find",
		"url-parts",
		"utf8",
		"uuid",
		"varint",
	} {
		full := path.Join("github.com/rattlery", folder)
		names[full] = namePrefix + path.Base(full)
	}

	return names
}
