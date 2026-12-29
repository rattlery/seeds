// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

const (
	site     = "https://rattlery.dev"
	pageFile = "index.html"
)

// The files host forbids styles and scripts, so the page only has what a browser does by itself.
const pageText = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>Rattlery for cargo rattle</title>
</head>
<body>
<h1>Rattlery for cargo rattle</h1>
<p>A list of Rattle packages for the foundation's cargo rattle, from Rattlery, the package hub for Rattle.
Rattlery publishes these libraries from <a href="https://github.com/rattlery/seeds">public source</a>.
It re-checks proofs on its own servers, and each package's page shows where that stands.</p>
<h2>First try</h2>
<p>On x86-64 Linux, with cargo installed.</p>
<p><code>curl -fsSL https://rattlefoundation.org/install.sh | sh &amp;&amp; . ~/.rattle/env</code></p>
<p><code>cargo rattle new app &amp;&amp; cd app</code></p>
<p><code>cargo rattle add {{.Example}} --index {{.Base}}</code></p>
<p>Then add <code>hex</code> to the deps of <code>app</code> in <code>Rattle.json</code>:</p>
<p><code>"deps": ["std", "hex"]</code></p>
<p>For another package, use its name from the table. In deps, leave out <code>rattlery__</code>
and write <code>-</code> as <code>_</code>.</p>
<p>In the app that <code>cargo rattle new</code> writes, mark each function that calls these packages
<code>#[unconfined]</code>, or <code>cargo rattle prove</code> refuses it.</p>
<h2>Packages</h2>
<p>If you use rtly, the package manager from Rattlery, you do not need this list.
See <a href="{{.Site}}">rattlery.dev</a>.</p>
<table border="1" cellpadding="4" cellspacing="0" width="100%">
<thead>
<tr align="left"><th>Package</th><th>Version</th><th>Description</th></tr>
</thead>
<tbody>
{{- range .Rows}}
<tr valign="top"><td><a href="{{$.Site}}/{{.Full}}">{{.Name}}</a></td>
<td>{{.Version}}{{if .Yanked}} (yanked){{end}}</td><td>{{.Description}}</td></tr>
{{- end}}
</tbody>
</table>
</body>
</html>
`

type row struct {
	found

	Full string
}

func (ix *index) page(entries []found) error {
	full := map[string]string{}
	for name, short := range ix.names {
		full[short] = name
	}

	rows := make([]row, len(entries))
	for i, entry := range entries {
		rows[i] = row{found: entry, Full: full[entry.Name]}
		// The link already names the package in full.
		rows[i].Description = strings.TrimSuffix(entry.Description, describe("", full[entry.Name]))
	}

	parsed, err := template.New(pageFile).Parse(pageText)
	if err != nil {
		return fmt.Errorf("parse the page: %w", err)
	}

	var buf bytes.Buffer

	err = parsed.Execute(&buf, struct {
		Base, Site, Example string
		Rows                []row
	}{Base: ix.base, Site: site, Example: namePrefix + "hex", Rows: rows})
	if err != nil {
		return fmt.Errorf("fill the page: %w", err)
	}

	return ix.write(pageFile, buf.Bytes())
}
