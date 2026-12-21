// Command sign is offline maintainer tooling. It is never linked into the launcher.
package main

import (
	"bytes"
	"codexswitch/internal/update"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func require(ok bool) {
	if !ok {
		fmt.Fprintln(os.Stderr, "Release validation failed. Check version, public key and assets.")
		os.Exit(1)
	}
}
func main() {
	require(len(os.Args) >= 2)
	mode := os.Args[1]
	if mode == "version" {
		fmt.Print(update.Version)
		return
	}
	if mode == "keygen" {
		require(len(os.Args) == 3 && filepath.IsAbs(os.Args[2]))
		root, e := os.Getwd()
		require(e == nil)
		rel, e := filepath.Rel(root, os.Args[2])
		require(e != nil || strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
		pub, key, e := ed25519.GenerateKey(rand.Reader)
		require(e == nil)
		f, e := os.OpenFile(os.Args[2], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		require(e == nil)
		_, e = f.WriteString(hex.EncodeToString(key.Seed()))
		require(e == nil && f.Sync() == nil && f.Close() == nil)
		fmt.Println("Public key:", hex.EncodeToString(pub))
		return
	}
	require(len(os.Args) == 4 && update.CanInstall() && os.Args[2] == update.Version)
	pub, e := hex.DecodeString(update.PublicKey)
	require(e == nil)
	dir := os.Args[3]
	read := func(name string) []byte {
		data, e := os.ReadFile(filepath.Join(dir, name))
		require(e == nil)
		return data
	}
	exe := read(update.File)
	m, e := update.Describe(update.Version, exe)
	require(e == nil)
	if mode == "sign" {
		seed, e := hex.DecodeString(os.Getenv("CODEXSWITCH_SIGNING_SEED"))
		require(e == nil && len(seed) == 32)
		key := ed25519.NewKeyFromSeed(seed)
		require(bytes.Equal(pub, key.Public().(ed25519.PublicKey)))
		for name, b := range map[string][]byte{
			update.ManifestFile: m.Bytes(), update.Sums: m.Checksums(), update.File + ".sig": ed25519.Sign(key, exe), update.ManifestFile + ".sig": ed25519.Sign(key, m.Bytes()),
		} {
			require(os.WriteFile(filepath.Join(dir, name), b, 0600) == nil)
		}
	} else {
		require(mode == "verify")
	}
	proof := update.Proof{Manifest: read(update.ManifestFile), Signature: read(update.ManifestFile + ".sig"), BinarySignature: read(update.File + ".sig"), Checksums: read(update.Sums)}
	require(proof.Verify(pub, update.Version, exe) == nil)
}
