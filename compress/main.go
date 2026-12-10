// Command compress builds ensip15/spec.bin and nf/nf.bin from the spec files
// in compress/data, and with -download, first syncs the spec and tests from
// https://github.com/adraffy/ens-normalize-derive.
//
//	go generate ./...                  # rebuild from compress/data
//	go run ./compress -download        # sync from derive (main), then rebuild
//	go run ./compress -download -ref <commit>
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/adraffy/go-ens-normalize/internal/codec"
)

const repo = "https://raw.githubusercontent.com/adraffy/ens-normalize-derive"

// files to sync: derive path => local path (relative to the module root)
var downloads = [][2]string{
	{"output/spec.json", "compress/data/spec.json"},
	{"output/nf.json", "compress/data/nf.json"},
	{"output/tests.json", "ensip15/tests.json"},
	{"output/nf-tests.json", "nf/nf-tests.json"},
}

func main() {
	log.SetFlags(0)
	download := flag.Bool("download", false, "sync spec and tests from ens-normalize-derive first")
	ref := flag.String("ref", "main", "ens-normalize-derive git ref to download")
	root := flag.String("root", "", "module root (default: nearest go.mod)")
	flag.Parse()

	dir := *root
	if dir == "" {
		var err error
		if dir, err = findModuleRoot(); err != nil {
			log.Fatal(err)
		}
	}
	if *download {
		for _, x := range downloads {
			url := fmt.Sprintf("%s/%s/%s", repo, *ref, x[0])
			if err := fetch(url, filepath.Join(dir, x[1])); err != nil {
				log.Fatal(err)
			}
			log.Printf("downloaded %s", x[1])
		}
	}
	if err := build(dir); err != nil {
		log.Fatal(err)
	}
}

func build(dir string) error {
	specBytes, err := os.ReadFile(filepath.Join(dir, "compress/data/spec.json"))
	if err != nil {
		return err
	}
	nfBytes, err := os.ReadFile(filepath.Join(dir, "compress/data/nf.json"))
	if err != nil {
		return err
	}
	var spec codec.Spec
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		return fmt.Errorf("spec.json: %w", err)
	}
	var nf codec.NF
	if err := json.Unmarshal(nfBytes, &nf); err != nil {
		return fmt.Errorf("nf.json: %w", err)
	}

	specHash := sha256Hex(specBytes)
	nfHash := sha256Hex(nfBytes)
	if err := checkTestsVersion(filepath.Join(dir, "ensip15/tests.json"), specHash, nfHash); err != nil {
		return err
	}
	log.Printf("Unicode: %s", spec.Unicode)
	log.Printf("   CLDR: %s", spec.CLDR)
	log.Printf("   Spec: %s", specHash)
	log.Printf("     NF: %s", nfHash)

	specEnc, err := codec.EncodeSpec(&spec)
	if err != nil {
		return fmt.Errorf("spec.json: %w", err)
	}
	nfEnc, err := codec.EncodeNF(&nf)
	if err != nil {
		return fmt.Errorf("nf.json: %w", err)
	}
	if err := writeBin(filepath.Join(dir, "ensip15/spec.bin"), specEnc); err != nil {
		return err
	}
	return writeBin(filepath.Join(dir, "nf/nf.bin"), nfEnc)
}

// tests.json starts with {"name": "version", "spec_hash": ..., "nf_hash": ...}
func checkTestsVersion(path, specHash, nfHash string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var tests []struct {
		Name     string `json:"name"`
		SpecHash string `json:"spec_hash"`
		NFHash   string `json:"nf_hash"`
	}
	if err := json.Unmarshal(b, &tests); err != nil {
		return fmt.Errorf("tests.json: %w", err)
	}
	if len(tests) == 0 || tests[0].Name != "version" {
		return errors.New("tests.json: expected version entry")
	}
	if v := tests[0]; v.SpecHash != specHash || v.NFHash != nfHash {
		return fmt.Errorf("tests.json is for a different spec: spec %s, nf %s", v.SpecHash, v.NFHash)
	}
	return nil
}

func writeBin(path string, e *codec.Encoder) error {
	magic := codec.OptimalMagic(e.Symbols)
	b, err := magic.Encode(e.Symbols)
	if err != nil {
		return err
	}
	old, _ := os.ReadFile(path)
	status := "unchanged"
	if !bytes.Equal(old, b) {
		status = fmt.Sprintf("was %d", len(old))
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
	log.Printf("wrote %s: %d bytes (%s), widths %v", filepath.Base(path), len(b), status, magic.Widths)
	return nil
}

func fetch(url, path string) error {
	client := http.Client{Timeout: time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func findModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found")
		}
		dir = parent
	}
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
