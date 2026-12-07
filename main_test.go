package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"strings"
	"testing"
)

// TestPack parses the CRX back field by field and checks what Chrome checks:
// the magic and version, the RSA signature over the signed data and the zip,
// the crx_id derived from the public key, and the zip carried untouched.
func TestPack(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	zip := []byte("PK\x03\x04 not really a zip")
	crx, id, err := pack(zip, key)
	if err != nil {
		t.Fatal(err)
	}

	if string(crx[:4]) != "Cr24" || binary.LittleEndian.Uint32(crx[4:8]) != 3 {
		t.Fatalf("bad magic or version: %q", crx[:8])
	}
	n := binary.LittleEndian.Uint32(crx[8:12])
	header, body := crx[12:12+n], crx[12+n:]
	if !bytes.Equal(body, zip) {
		t.Fatal("zip not carried untouched after the header")
	}

	h := fields(t, header)
	proof := fields(t, h[fieldHeaderRSAProof])
	signedData := h[fieldHeaderSignedData]
	pub, err := x509.ParsePKIXPublicKey(proof[fieldProofPublicKey])
	if err != nil {
		t.Fatal(err)
	}
	if !key.PublicKey.Equal(pub) {
		t.Fatal("header public key is not the signing key's")
	}

	sum := sha256.Sum256(proof[fieldProofPublicKey])
	if got := fields(t, signedData)[fieldSignedDataCrxID]; !bytes.Equal(got, sum[:16]) {
		t.Fatalf("crx_id = %x, want %x", got, sum[:16])
	}
	var want []byte
	for _, b := range sum[:16] {
		want = append(want, 'a'+b>>4, 'a'+b&0xf)
	}
	if id != string(want) {
		t.Fatalf("id = %s, want %s", id, want)
	}

	msg := sha256.New()
	msg.Write([]byte(signedDataPrefix))
	msg.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(signedData))))
	msg.Write(signedData)
	msg.Write(zip)
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, msg.Sum(nil), proof[fieldProofSignature]); err != nil {
		t.Fatalf("signature does not verify: %v", err)
	}
}

func TestParseKey(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8 := func(k any) string {
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			t.Fatal(err)
		}
		return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	}
	pkcs1 := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)}))
	corrupt := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{0, 0, 0}}))
	weakKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		pem    string
		wantOK bool
	}{
		"pkcs1 rsa":        {pkcs1, true},
		"pkcs8 rsa":        {pkcs8(rsaKey), true},
		"no trailing \\n":  {pkcs1[:len(pkcs1)-1], true},
		"crlf (windows)":   {strings.ReplaceAll(pkcs1, "\n", "\r\n"), true},
		"rsa 1024":         {pkcs8(weakKey), false},
		"pkcs8 ecdsa":      {pkcs8(ecKey), false},
		"garbage":          {"not a key", false},
		"empty (unset)":    {"", false},
		"corrupt pem body": {corrupt, false},
	} {
		t.Run(name, func(t *testing.T) {
			key, err := parseKey(tc.pem)
			if tc.wantOK && (err != nil || !key.Equal(rsaKey)) {
				t.Fatalf("parseKey: %v", err)
			}
			if !tc.wantOK && err == nil {
				t.Fatal("parseKey accepted a key it must reject")
			}
		})
	}
}

// fields decodes a protobuf message of length-delimited fields, the only wire
// type CRX3 uses.
func fields(t *testing.T, b []byte) map[uint64][]byte {
	t.Helper()
	m := map[uint64][]byte{}
	for len(b) > 0 {
		tag, n := binary.Uvarint(b)
		if n <= 0 || tag&7 != 2 {
			t.Fatalf("bad tag %d", tag)
		}
		b = b[n:]
		l, n := binary.Uvarint(b)
		if n <= 0 || l > uint64(len(b)-n) {
			t.Fatalf("bad length %d", l)
		}
		m[tag>>3] = b[n : n+int(l)]
		b = b[n+int(l):]
	}
	return m
}
