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
			"Rattlery checks each package's proofs again on its own servers.</p>",
		"rtly, the package manager from Rattlery,",
		"<code>cargo rattle add rattlery__hex --index " + listBase + "</code>",
		"<code>curl -fsSL https://rattlefoundation.org/install.sh | sh &amp;&amp; . ~/.rattle/env</code>",
		`<code>"crates": {"app": {"deps": ["std", "hex"]}}</code>`,
		`<a href="https://rattlery.dev/github.com/rattlery/hex">rattlery__hex</a>`,
		`<td>1.0.0&#34;&lt;i&gt; (yanked)</td><td>&lt;script&gt;x&lt;/script&gt; &amp; &#34;y&#34;</td>`,
	} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("page lacks %s:\n%s", want, got)
		}
	}

	if bytes.Contains(got, []byte("<script")) {
		t.Errorf("page has a script:\n%s", got)
	}
}
