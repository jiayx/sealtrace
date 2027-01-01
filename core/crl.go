package core

import (
	"bytes"
	"crypto/x509"
	"fmt"
	"slices"
	"time"
)

type Source struct {
	URL     string
	State   string
	Number  string
	Issued  string
	Next    string
	Entries int
	list    *x509.RevocationList
}

type Report struct {
	Verdict   string
	Reason    string
	Protocol  string
	Serial    string
	Expires   string
	RevokedAt string
	CheckedAt string
	Selected  string
	Sources   []Source
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func (a *authorities) inspect(url string, data []byte, now time.Time) Source {
	out := Source{URL: url, State: "invalid"}
	crl, err := x509.ParseRevocationList(data)
	if err != nil || !bytes.Equal(crl.Raw, data) || crl.Number == nil || crl.Number.Sign() < 0 ||
		len(crl.AuthorityKeyId) == 0 || !crl.NextUpdate.After(crl.ThisUpdate) {
		return out
	}
	// Only full, direct ICAO lists. A delta, a partition, or an indirect
	// list cannot prove absence for this issuer. Fail closed on new scopes.
	for _, ext := range crl.Extensions {
		if id := ext.Id.String(); ext.Critical || id == "2.5.29.27" || id == "2.5.29.28" {
			return out
		}
	}
	out.State = "badSignature"
	if !slices.ContainsFunc(a.roots, func(ca *x509.Certificate) bool {
		return bytes.Equal(crl.AuthorityKeyId, ca.SubjectKeyId) &&
			sameName(crl.RawIssuer, ca.RawSubject) &&
			!crl.ThisUpdate.Before(ca.NotBefore) && !crl.ThisUpdate.After(ca.NotAfter) &&
			ca.KeyUsage&x509.KeyUsageCRLSign != 0 && crl.CheckSignatureFrom(ca) == nil
	}) {
		return out
	}
	for _, entry := range crl.RevokedCertificateEntries {
		if entry.SerialNumber.Sign() <= 0 || entry.ReasonCode == 8 || entry.RevocationTime.After(crl.ThisUpdate) {
			return Source{URL: url, State: "invalid"}
		}
		for _, ext := range entry.Extensions {
			if ext.Critical || ext.Id.String() == "2.5.29.29" {
				return Source{URL: url, State: "invalid"}
			}
		}
	}
	out.list = crl
	out.Number = crl.Number.String()
	out.Issued = stamp(crl.ThisUpdate)
	out.Next = stamp(crl.NextUpdate)
	out.Entries = len(crl.RevokedCertificateEntries)
	switch {
	case now.Before(crl.ThisUpdate):
		out.State = "future"
	case !now.Before(crl.NextUpdate):
		out.State = "expired"
	default:
		out.State = "verified"
	}
	return out
}

// Both endpoints publish the same complete list. CSCA keys roll over,
// so the CRL's AKI identifies its signer, not necessarily the DSC's issuer key.
func decide(card *Scan, sources []Source, now time.Time) Report {
	r := Report{Verdict: "unknown", CheckedAt: stamp(now), Sources: sources}
	if card != nil {
		if card.status != "ready" || card.serial == nil {
			r.Reason = "untrusted"
			return r
		}
		r.Serial = fmt.Sprintf("%X", card.serial.Bytes())
		r.Expires = stamp(card.notAfter)
		r.Protocol = card.protocol
	}
	var best *x509.RevocationList
	for _, s := range sources {
		if s.State != "verified" || s.list == nil {
			continue
		}
		candidate := s.list
		if best != nil {
			order := candidate.Number.Cmp(best.Number)
			if !sameName(best.RawIssuer, candidate.RawIssuer) ||
				(order == 0 && !bytes.Equal(best.RawTBSRevocationList, candidate.RawTBSRevocationList)) ||
				order*candidate.ThisUpdate.Compare(best.ThisUpdate) < 0 {
				r.Reason = "conflict"
				return r
			}
			if order <= 0 {
				continue
			}
		}
		best = candidate
	}
	if best == nil {
		r.Reason = "noList"
		return r
	}
	if card == nil {
		r.Selected = best.Number.String()
		r.Verdict = "sources"
		return r
	}
	if !sameName(card.issuer, best.RawIssuer) {
		r.Reason = "issuer"
		return r
	}
	r.Selected = best.Number.String()
	for _, entry := range best.RevokedCertificateEntries {
		if card.serial.Cmp(entry.SerialNumber) == 0 {
			r.Verdict = "revoked"
			r.RevokedAt = stamp(entry.RevocationTime)
			return r
		}
		if card.issuerSerial != nil && card.issuerSerial.Cmp(entry.SerialNumber) == 0 {
			r.Reason = "authorityRevoked"
		}
	}
	if r.Reason != "" {
		return r
	}
	// Expired certificates can be removed from CRLs. A CRL from before
	// this certificate existed is also insufficient evidence of absence.
	if now.Before(card.notBefore) || now.After(card.notAfter) {
		r.Reason = "validity"
		return r
	}
	if best.ThisUpdate.Before(card.notBefore) {
		r.Reason = "predates"
		return r
	}
	r.Verdict = "notListed"
	return r
}
