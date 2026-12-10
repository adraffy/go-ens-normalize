# go-ens-normalize
0-dependency [ENSIP-15](https://docs.ens.domains/ensip/15) in Go

* 🏛️ Spec: [adraffy/ens-normalize-derive](https://github.com/adraffy/ens-normalize-derive)
	* Unicode: `18.0.0`
	* CLDR: `48.2`
	* Spec Hash: [`b7fd265461b6d4a560fb68387aa6211252a4ac17fe65e3d1475571417e39461a`](https://github.com/adraffy/ens-normalize-derive/blob/main/output/spec.json)
* ✅️ Passes **100%** [ENSIP-15 Validation Tests](./ensip15/ensip15_test.go)
* ✅️ Passes **100%** [Unicode Normalization Tests](./nf/nf_test.go)
* ✅️ Same error messages as the [reference implementation](https://github.com/adraffy/ens-normalize-derive/blob/main/src/ensip15.ts)

`go get github.com/adraffy/go-ens-normalize@latest`

### Primary API

```go
// global functions will panic on invalid names
ensip15.Normalize("RaFFY🚴‍♂️.eTh") // "raffy🚴‍♂.eth"

// works like Normalize()
ensip15.Beautify("1⃣2⃣.eth"); // "1️⃣2️⃣.eth"

// member functions return ("", err) on invalid names
ens := ensip15.Shared()
norm, err := ens.Normalize("a_")
```

#### Singleton
```go
ens := ensip15.Shared() // singleton
ens := ensip15.New() // new instance

nf := ensip15.Shared().NF() // singleton
nf := nf.New() // new instance
```

### Error Handling

All [errors](./ensip15/errors.go) are safe to print, and match the reference implementation's messages.

```go
_, err := ens.Normalize("a.b_c")
var e *ensip15.InvalidLabelError
errors.As(err, &e)                            // e.Index == 1, e.Label == "b_c"
errors.Is(err, ensip15.ErrLeadingUnderscore)  // true
err.Error() // Invalid label "b_c"‎: underscore allowed only at start
```

### Label Types

```go
for _, label := range ens.Labels("Raffy.€100.💩.ελλάδα") {
	label.Group.String() // "ASCII", "Common", "Emoji", "Greek"
}
// each label has Output, or Err (*InvalidLabelError)
```

### Utilities

Normalize name fragments for substring search:

```go
ensip15.Shared().NormalizeFragment("AB--", false) // "ab--"
ensip15.Shared().NormalizeFragment("..\u0300", false) // "..̀"
ensip15.Shared().NormalizeFragment("\u03BF\u043E", false) // "οо"
// note: Normalize() errors on these inputs
```

Construct safe strings:

```go
ensip15.Shared().SafeCodepoint(0x303) // "◌̃"‎ {303}
ensip15.Shared().SafeCodepoint(0xFE0F) // "{FE0F}"
ensip15.Shared().SafeImplode([]rune{0x303, 0xFE0F}) // "◌̃{FE0F}"
```

### Unicode Normalization Forms

```go
ensip15.Shared().NF().NFC([]rune{0x65, 0x300}) // [0xE8]
ensip15.Shared().NF().NFD([]rune{0xE8})        // [0x65, 0x300]
```

## Build

* `go run ./compress -download` — sync the spec and tests from [ens-normalize-derive](https://github.com/adraffy/ens-normalize-derive) and rebuild the binaries
* `go generate ./...` — rebuild the binaries from [`compress/data`](./compress/data)
* `go test ./...`

See [compress](./compress/).
