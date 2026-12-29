// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"testing"
)

func TestPageEscapesEveryValueAndLinksTheFullName(t *testing.T) {
	t.Parallel()

	listing := &index{
		out: t.TempDir(), base: listBase, source: hubBase, first: false, fetch: nil,
		names: map[string]string{full: namePrefix + "hex"},
	}
	entries := []found{{
		Name: namePrefix + "hex", Version: `1.0.0"<i>`, Yanked: true,
		Description: describe(`<script>x</script> & "y"`, full), From: "",
	}}

	err := listing.page(entries)
	if err != nil {
		t.Fatal(err)
	}

	got := contents(t, listing.out, pageFile)
	for _, want := range []string{
		"<p>A list of Rattle packages for the foundation's cargo rattle, from Rattlery, the package hub for Rattle.\n" +
			`Rattlery publishes these libraries from <a href="https://github.com/rattlery/seeds">public source</a>.` +
			"\nIt re-checks proofs on its own servers, and each package's page shows where that stands.</p>",
		"rtly, the package manager from Rattlery,",
		"<code>cargo rattle add rattlery__hex --index " + listBase + "</code>",
		"<code>curl -fsSL https://rattlefoundation.org/install.sh | sh &amp;&amp; . ~/.rattle/env</code>",
		`<code>"deps": ["std", "hex"]</code>`,
		"In deps, leave out <code>rattlery__</code>",
		"mark each function that calls these packages\n<code>#[unconfined]</code>",
		`<a href="https://rattlery.dev/github.com/rattlery/hex">rattlery__hex</a>`,
		`<td>1.0.0&#34;&lt;i&gt; (yanked)</td><td>&lt;script&gt;x&lt;/script&gt; &amp; &#34;y&#34;</td>`,
	} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("page lacks %s:\n%s", want, got)
		}
	}

	for _, never := range []string{"<script", "<link", "url(", "@import"} {
		if bytes.Contains(got, []byte(never)) {
			t.Errorf("page has %s:\n%s", never, got)
		}
	}
}
