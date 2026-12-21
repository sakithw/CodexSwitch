package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	File         = "CodexSwitch.exe"
	ManifestFile = "update-manifest.json"
	Sums         = "SHA256SUMS.txt"
	MaxSize      = 10_000_000
)

var (
	ErrVerify   = errors.New("Verification failed")
	ErrConfig   = errors.New("Installation disabled. Signing key not configured.")
	ErrStorage  = errors.New("Use a writable folder with enough free space.")
	ErrBusy     = errors.New("Close other CodexSwitch windows and retry.")
	ErrRecovery = errors.New("Recovery required. Keep the previous copy and see the update guide.")
)

type Manifest struct {
	Application string `json:"application"`
	Version     string `json:"version"`
	Platform    string `json:"platform"`
	Filename    string `json:"filename"`
	Size        int    `json:"size"`
	SHA256      string `json:"sha256"`
}
type Proof struct {
	Manifest        []byte
	Signature       []byte
	BinarySignature []byte
	Checksums       []byte
}

func trusted() ed25519.PublicKey {
	k, e := hex.DecodeString(PublicKey)
	if e != nil || len(k) != 32 || bytes.Equal(k, make([]byte, 32)) {
		return nil
	}
	return k
}
func Configured() bool               { return trusted() != nil }
func CanInstall() bool               { return Configured() && Stable(Version) }
func (m Manifest) Bytes() []byte     { b, _ := json.Marshal(m); return b }
func (m Manifest) Checksums() []byte { return []byte(m.SHA256 + "  " + File + "\n") }
func Describe(v string, b []byte) (Manifest, error) {
	if !Stable(v) || len(b) < 128 || len(b) > MaxSize || string(b[:2]) != "MZ" {
		return Manifest{}, ErrVerify
	}
	n := int(binary.LittleEndian.Uint32(b[60:]))
	if n+26 > len(b) || string(b[n:n+6]) != "PE\x00\x00\x64\x86" || binary.LittleEndian.Uint16(b[n+22:])&0x2002 != 2 || binary.LittleEndian.Uint16(b[n+24:]) != 0x20b {
		return Manifest{}, ErrVerify
	}
	return Manifest{"CodexSwitch", v, "windows-amd64", File, len(b), fmt.Sprintf("%x", sha256.Sum256(b))}, nil
}
func (p Proof) verifyMetadata(k ed25519.PublicKey, v string, size int) error {
	if len(k) != ed25519.PublicKeySize {
		return ErrConfig
	}
	if len(p.Manifest) > 2048 || !ed25519.Verify(k, p.Manifest, p.Signature) || len(p.BinarySignature) != 64 {
		return ErrVerify
	}
	var m Manifest
	if json.Unmarshal(p.Manifest, &m) != nil || !bytes.Equal(m.Bytes(), p.Manifest) || !Stable(v) || m.Version != v || m.Application != "CodexSwitch" || m.Platform != "windows-amd64" || m.Filename != File || m.Size != size || size < 128 || size > MaxSize || !bytes.Equal(p.Checksums, m.Checksums()) {
		return ErrVerify
	}
	if b, err := hex.DecodeString(m.SHA256); err != nil || len(b) != 32 || hex.EncodeToString(b) != m.SHA256 {
		return ErrVerify
	}
	return nil
}
func (p Proof) Verify(k ed25519.PublicKey, v string, b []byte) error {
	if err := p.verifyMetadata(k, v, len(b)); err != nil {
		return err
	}
	m, err := Describe(v, b)
	if err != nil || !bytes.Equal(m.Bytes(), p.Manifest) || !ed25519.Verify(k, b, p.BinarySignature) {
		return ErrVerify
	}
	return nil
}
