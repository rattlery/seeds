// Copyright 2026 Rattlery contributors
// SPDX-License-Identifier: Apache-2.0

// Command rattleindex adds the newest version of each listed library to a static package index for cargo rattle.
//
//	rattleindex -out <folder that holds the served index> [-base <its address>] [-source <files host>]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	mostBytes = 32 << 20
	timeLimit = 5 * time.Minute
)

var errDownload = errors.New("download failed")

func download(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", address, err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", address, err)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, mostBytes+1))

	err = errors.Join(err, response.Body.Close())
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", address, err)
	}

	if response.StatusCode != http.StatusOK || len(data) > mostBytes {
		return nil, fmt.Errorf(
			"%w: %s answered %d with %d bytes",
			errDownload,
			address,
			response.StatusCode,
			len(data),
		)
	}

	return data, nil
}

func run(args []string) error {
	flags := flag.NewFlagSet("rattleindex", flag.ContinueOnError)
	out := flags.String("out", "", "folder of the index")
	base := flags.String(
		"base",
		"https://files.rattlery.com/rattle-index/",
		"address the folder is served at",
	)
	source := flags.String("source", "https://files.rattlery.com", "files host of the hub")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("read the flags: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeLimit)
	defer cancel()

	added, err := update(
		ctx,
		&index{out: *out, base: *base, source: *source, names: indexNames(), fetch: download},
	)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(os.Stdout, "added", added)
	if err != nil {
		return fmt.Errorf("print result: %w", err)
	}

	return nil
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("rattleindex: ")

	err := run(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
}
