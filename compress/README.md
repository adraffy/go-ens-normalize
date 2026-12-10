# compress

Builds the embedded binaries from the spec files:

* [`data/spec.json`](./data/spec.json) → [`ensip15/spec.bin`](../ensip15/spec.bin)
* [`data/nf.json`](./data/nf.json) → [`nf/nf.bin`](../nf/nf.bin)

The encoder is [`internal/codec`](../internal/codec). It picks the bit widths that make each file smallest, and the widths are stored in the file.

## Update the spec

```sh
go run ./compress -download   # sync spec.json, nf.json, tests.json, nf-tests.json from ens-normalize-derive
go test ./...
```

`-ref <commit>` downloads a specific version instead of `main`.

## Rebuild

```sh
go generate ./...
```

`go test ./...` fails if the binaries don't match `data/`, or if `ensip15/tests.json` was made for a different spec (its first entry has the spec and NF hashes).
