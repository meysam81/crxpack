// Command crxpack wraps an extension zip in a CRX3 package signed with the RSA
// key in CHROME_SIGNING_PRIVATE_KEY (the PEM itself, PKCS#1 or PKCS#8). It
// prints the extension id the key yields.
//
// Standard library only, so no third-party code ever sees the signing key.
// The format is Chromium's components/crx_file/crx3.proto: "Cr24", version 3,
// a protobuf CrxFileHeader, then the zip.
//
// Usage: crxpack <in.zip> <out.crx>
//
//	crxpack -version
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
)

const keyEnv = "CHROME_SIGNING_PRIVATE_KEY"

// version is set by goreleaser (-X main.version) to the release, without the v.
var version = "dev"

// signedDataPrefix opens the bytes a CRX3 signature covers (crx3.proto).
const signedDataPrefix = "CRX3 SignedData\x00"

// Field numbers from crx3.proto.
const (
	fieldHeaderRSAProof   = 2     // CrxFileHeader.sha256_with_rsa
	fieldHeaderSignedData = 10000 // CrxFileHeader.signed_header_data
	fieldProofPublicKey   = 1     // AsymmetricKeyProof.public_key
	fieldProofSignature   = 2     // AsymmetricKeyProof.signature
	fieldSignedDataCrxID  = 1     // SignedData.crx_id
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-version" {
		fmt.Println(version)
		return
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: crxpack <in.zip> <out.crx> | crxpack -version")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Getenv(keyEnv)); err != nil {
		fmt.Fprintln(os.Stderr, "crxpack:", err)
		os.Exit(1)
	}
}

func run(in, out, keyPEM string) error {
	key, err := parseKey(keyPEM)
	if err != nil {
		return err
	}
	zip, err := os.ReadFile(in) //nolint:gosec // operator-supplied path
	if err != nil {
		return err
	}
	crx, id, err := pack(zip, key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, crx, 0o644); err != nil { //nolint:gosec // operator artifact, world-readable by design
		return err
	}
	fmt.Printf("Wrote %s (extension id %s)\n", out, id)
	return nil
}

func parseKey(s string) (*rsa.PrivateKey, error) {
	// pem.Decode rejects CRLF line endings, which a secret pasted from
	// Windows keeps; the openssl step this replaced accepted them.
	block, _ := pem.Decode([]byte(strings.ReplaceAll(s, "\r\n", "\n")))
	if block == nil {
		return nil, errors.New(keyEnv + " holds no PEM block")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", keyEnv, err)
		}
		var ok bool
		if key, ok = k.(*rsa.PrivateKey); !ok {
			return nil, fmt.Errorf("%s is a %T key, want RSA", keyEnv, k)
		}
	}
	if n := key.N.BitLen(); n < 2048 {
		return nil, fmt.Errorf("%s is a %d-bit key, want at least 2048", keyEnv, n)
	}
	return key, nil
}

// pack returns the signed CRX3 file for zip and the extension id of key.
func pack(zip []byte, key *rsa.PrivateKey) ([]byte, string, error) {
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(pub)
	crxID := sum[:16]
	signedData := field(nil, fieldSignedDataCrxID, crxID)

	h := sha256.New()
	h.Write([]byte(signedDataPrefix))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(signedData)))) //nolint:gosec // 18 bytes
	h.Write(signedData)
	h.Write(zip)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return nil, "", err
	}

	proof := field(field(nil, fieldProofPublicKey, pub), fieldProofSignature, sig)
	header := field(field(nil, fieldHeaderRSAProof, proof), fieldHeaderSignedData, signedData)

	crx := []byte("Cr24")
	crx = binary.LittleEndian.AppendUint32(crx, 3)
	crx = binary.LittleEndian.AppendUint32(crx, uint32(len(header))) //nolint:gosec // a few KiB even for an 8192-bit key
	crx = append(crx, header...)
	crx = append(crx, zip...)

	// Chrome spells the id as the crx_id's hex digits mapped 0-f to a-p.
	id := make([]byte, 0, 2*len(crxID))
	for _, b := range crxID {
		id = append(id, 'a'+b>>4, 'a'+b&0xf)
	}
	return crx, string(id), nil
}

// field appends a length-delimited protobuf field (wire type 2) holding b.
func field(dst []byte, num uint64, b []byte) []byte {
	dst = binary.AppendUvarint(dst, num<<3|2)
	dst = binary.AppendUvarint(dst, uint64(len(b)))
	return append(dst, b...)
}
