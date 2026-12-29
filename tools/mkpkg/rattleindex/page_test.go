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
		"<p>Rattle packages you can add with the foundation's <code>cargo rattle</code>. They come from Rattlery,\n" +
			"the package hub for Rattle. Rattlery publishes these libraries from\n" +
			`<a href="https://github.com/rattlery/seeds">public source</a>.` +
			"\nIt re-checks their proofs on its own servers, and each package's page shows the result so far.</p>",
		"With rtly, Rattlery's own package manager, you do not need the steps above.",
		"<code>cargo rattle add rattlery__hex --index " + listBase + "</code>",
		"<code>curl -fsSL https://rattlefoundation.org/install.sh | sh &amp;&amp; . ~/.rattle/env</code>",
		`<code>"deps": ["std", "hex"]</code>`,
		"In deps, leave out <code>rattlery__</code>",
		"mark the calling function <code>#[unconfined]</code>. Without the mark,\n" +
			"<code>cargo rattle prove</code> refuses it.",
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
