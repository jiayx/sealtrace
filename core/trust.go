// Package core is SealTrace's mobile binding. Only a verified certificate
// reference lives past an NFC session. No personal data enters the CRL client.
package core

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"log/slog"
	"math/big"
	"sync"
	"time"

	"github.com/gmrtd/gmrtd/cms"
	"github.com/gmrtd/gmrtd/document"
)

func init() {
	// Protocol diagnostics can contain APDUs. This library is the app's
	// entire Go runtime. Never forward Go or gmrtd logs to device logs.
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

const caName = "China Passport Country Signing Certificate"

type authorities struct {
	pool  cms.GenericCertPool
	roots []*x509.Certificate
}

var trusted = sync.OnceValues(loadAuthorities)

func loadAuthorities() (*authorities, error) {
	// Both embedded, independently signed lists are versioned by go.sum.
	// Require the same self-signed certificate in each, not just a matching CN.
	de, err := cms.GermanMasterList()
	if err != nil {
		return nil, err
	}
	nl, err := cms.DutchMasterList()
	if err != nil {
		return nil, err
	}
	inDutch := make(map[[32]byte]bool)
	for _, c := range nl.ByIssuerCountry("CN") {
		inDutch[sha256.Sum256(c.Raw)] = true
	}
	a := new(authorities)
	for _, c := range de.ByIssuerCountry("CN") {
		if !inDutch[sha256.Sum256(c.Raw)] {
			continue
		}
		root, err := x509.ParseCertificate(c.Raw)
		if err != nil || root.Subject.CommonName != caName ||
			len(root.Subject.Organization) != 1 || root.Subject.Organization[0] != "Chinese Government" ||
			!bytes.Equal(root.RawSubject, root.RawIssuer) || root.CheckSignatureFrom(root) != nil {
			continue
		}
		a.pool.AddCerts([]cms.Certificate{c})
		a.roots = append(a.roots, root)
	}
	if len(a.roots) == 0 {
		return nil, errors.New("no shared China Passport CSCA")
	}
	return a, nil
}

// Scan is intentionally opaque to gomobile. Never retain the transceiver,
// access key, APDU log, EF.SOD or any data group here.
type Scan struct {
	status              string
	protocol            string
	serial              *big.Int
	issuer              []byte
	issuerSerial        *big.Int
	notBefore, notAfter time.Time
}

// Status returns a stable code. Raw chip or parser errors never cross the bridge.
func (s *Scan) Status() string { return s.status }

func failure(code string) *Scan { return &Scan{status: code} }

func (a *authorities) signer(raw []byte, protocol string) *Scan {
	sod, err := document.NewSOD(raw)
	if err != nil || sod == nil || len(sod.SD.SignerInfos) != 1 ||
		len(sod.LdsSecurityObject.DataGroupHashValues) < 2 {
		return failure("invalidSod")
	}
	cfg := cms.NewDefaultCMSConfig()
	cfg.RequireDocumentSigner = true
	// Verify CMS content, signed attributes, signer identifier, signature,
	// document-signer profile, and issuer. Never take certificates[0].
	chain, err := sod.SD.VerifyWithConfig(cfg, &a.pool)
	if err != nil || len(chain) != 2 {
		return failure("untrusted")
	}
	cert, err := x509.ParseCertificate(chain[0])
	if err != nil || cert.IsCA || cert.SerialNumber.Sign() <= 0 {
		return failure("invalidSod")
	}
	root, err := x509.ParseCertificate(chain[1])
	if err != nil || !sameName(cert.RawIssuer, root.RawSubject) {
		return failure("untrusted")
	}
	return &Scan{
		status: "ready", protocol: protocol, serial: cert.SerialNumber,
		issuer: bytes.Clone(root.RawSubject), issuerSerial: root.SerialNumber,
		notBefore: cert.NotBefore, notAfter: cert.NotAfter,
	}
}

func sameName(x, y []byte) bool {
	if len(x) == 0 || len(y) == 0 {
		return false
	}
	if bytes.Equal(x, y) {
		return true
	}
	a, err := cms.ParseRDNSequence(x)
	if err != nil {
		return false
	}
	b, err := cms.ParseRDNSequence(y)
	return err == nil && a.Equal(*b)
}
