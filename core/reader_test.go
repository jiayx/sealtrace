package core

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type fakeTag struct {
	replies  [][]byte
	commands [][]byte
	stages   []string
}

func (t *fakeTag) Progress(stage string) { t.stages = append(t.stages, stage) }
func (t *fakeTag) Exchange(command []byte) []byte {
	t.commands = append(t.commands, bytes.Clone(command))
	if len(t.replies) == 0 {
		return nil
	}
	r := t.replies[0]
	t.replies = t.replies[1:]
	return r
}

func TestChipGates(t *testing.T) {
	ok := []byte{0x90, 0}
	missing := []byte{0x6a, 0x82}
	cases := []struct {
		name, code string
		responses  [][]byte
	}{
		{"link loss", "interrupted", nil},
		{"not a passport", "notPassport", [][]byte{ok, missing, missing}},
		{"BAC denied", "accessDenied", [][]byte{ok, missing, ok, {0x69, 0x82}}},
		{"malformed CardAccess", "notPassport", [][]byte{ok, ok, {0xFF, 0, 0, 0, 0x90, 0}}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			tag := &fakeTag{replies: tt.responses}
			got := Read(tag, "E12345678", "900508", "321201")
			if got.Status() != tt.code || got.serial != nil || !slices.Equal(tag.stages, []string{"access"}) {
				t.Fatalf("result %s, stages %v", got.Status(), tag.stages)
			}
			if len(tag.commands) >= 3 && tt.name == "BAC denied" {
				if !bytes.Equal(tag.commands[2], []byte{0, 0xA4, 4, 12, 7, 0xA0, 0, 0, 2, 0x47, 0x10, 1}) {
					t.Fatalf("unexpected applet selection %X", tag.commands[2])
				}
			}
		})
	}
	tag := new(fakeTag)
	for _, input := range [][3]string{{"E12-45678", "900508", "320101"}, {"E12345678", "900230", "320101"}, {"E12345678", "900508", "320100"}} {
		if Read(tag, input[0], input[1], input[2]).Status() != "invalidInput" || len(tag.commands) > 0 {
			t.Fatal("invalid input reached NFC")
		}
	}
}

// Construct an independent, synthetic EF.SOD with OpenSSL. Keys exist only in
// this test. They are never production trust anchors or part of a mobile build.
func TestSignedSecurityObject(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{Country: []string{"ZZ"}, CommonName: "SealTrace test CA"},
		NotBefore: now.Add(-24 * time.Hour), NotAfter: now.AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign, BasicConstraintsValid: true, IsCA: true,
	}
	root, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err = x509.ParseCertificate(root)
	if err != nil {
		t.Fatal(err)
	}
	testCA := &authorities{roots: []*x509.Certificate{ca}}
	if err := testCA.pool.Add(root); err != nil {
		t.Fatal(err)
	}
	dscKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	docSigner := &x509.Certificate{
		SerialNumber: big.NewInt(0xBADC0DE), Subject: pkix.Name{Country: []string{"ZZ"}, CommonName: "Test DS"},
		NotBefore: now.Add(-3 * time.Hour), NotAfter: now.AddDate(0, 3, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true,
	}
	cert, err := x509.CreateCertificate(rand.Reader, docSigner, ca, &dscKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := x509.MarshalPKCS8PrivateKey(dscKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := func(name, kind string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	type group struct {
		Number int
		Hash   []byte
	}
	a := sha256.Sum256([]byte("synthetic group 1"))
	b := sha256.Sum256([]byte("synthetic group 2"))
	lds, err := asn1.Marshal(struct {
		Version int
		Hash    pkix.AlgorithmIdentifier
		Groups  []group
	}{0, pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}}, []group{{1, a[:]}, {2, b[:]}}})
	if err != nil {
		t.Fatal(err)
	}
	// Generic CMS id-data occurs in Chinese SODs. Include a second embedded
	// certificate so the implementation must use SignerInfo to find the DSC.
	cmd := exec.CommandContext(t.Context(), "openssl", "cms", "-sign", "-binary", "-nodetach", "-nosmimecap", "-md", "sha256",
		"-signer", file("ds.pem", "CERTIFICATE", cert), "-inkey", file("key.pem", "PRIVATE KEY", secret),
		"-certfile", file("issuer.pem", "CERTIFICATE", root), "-outform", "DER")
	cmd.Stdin = bytes.NewReader(lds)
	der, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	sod, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassApplication, Tag: 23, IsCompound: true, Bytes: der})
	if err != nil {
		t.Fatal(err)
	}
	card := testCA.signer(sod, "BAC")
	if card.Status() != "ready" || card.serial.Cmp(docSigner.SerialNumber) != 0 {
		t.Fatal(card.Status())
	}
	real, err := trusted()
	if err != nil {
		t.Fatal(err)
	}
	if s := real.signer(sod, "BAC"); s.Status() != "untrusted" {
		t.Fatal("test CA trusted by production")
	}
	pos := bytes.Index(sod, a[:])
	if pos < 0 {
		t.Fatal("missing signed payload")
	}
	sod[pos] ^= 1
	if s := testCA.signer(sod, "BAC"); s.Status() != "untrusted" {
		t.Fatal("tampered payload accepted")
	}
	template := &x509.RevocationList{Number: big.NewInt(23), ThisUpdate: now.Add(-time.Hour), NextUpdate: now.Add(time.Hour)}
	for _, expected := range []string{"notListed", "revoked"} {
		raw, err := x509.CreateRevocationList(rand.Reader, template, ca, caKey)
		if err != nil {
			t.Fatal(err)
		}
		src := testCA.inspect("fixture", raw, now)
		got := decide(card, []source{src}, now)
		if got.Verdict != expected || got.Serial != "0BADC0DE" {
			t.Fatal(got)
		}
		template.RevokedCertificateEntries = []x509.RevocationListEntry{{
			SerialNumber: docSigner.SerialNumber, RevocationTime: now.Add(-2 * time.Hour),
		}}
	}
}
