# Changelog

## Unreleased

- The build proves that `encode` and `encode_nopad` write the RFC 4648 text at its stated length, that decoding it returns the input, and that `decode` and `decode_nopad` accept a text only if the matching encoder writes it.

## 0.1.3

- The README shows the full package name, `github.com/rattlery/base32`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `groups_of_five`, `index_ok`, each with contracts the build proves.

## 0.1.0

- First release.
