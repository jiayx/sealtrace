package core

import (
	"bytes"
	"crypto/x509"
	"encoding/json/v2"
	"fmt"
	"slices"
	"time"
)

type source struct {
	URL     string `json:"url"`
	State   string `json:"state"`
	Number  string `json:"number,omitempty"`
	Issued  string `json:"issued,omitempty"`
	Next    string `json:"next,omitempty"`
	Entries int    `json:"entries"`
	list    *x509.RevocationList
}

type report struct {
	Verdict   string   `json:"verdict"`
	Reason    string   `json:"reason,omitempty"`
	Protocol  string   `json:"protocol,omitempty"`
	Serial    string   `json:"serial,omitempty"`
	Expires   string   `json:"expires,omitempty"`
	RevokedAt string   `json:"revokedAt,omitempty"`
	CheckedAt string   `json:"checkedAt"`
	Selected  string   `json:"selected,omitempty"`
	Sources   []source `json:"sources"`
}

func (r report) encode() string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"verdict":"unknown","reason":"internal","sources":[]}`
	}
	return string(b)
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func (a *authorities) inspect(url string, data []byte, now time.Time) source {
	out := source{URL: url, State: "invalid"}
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
			return source{URL: url, State: "invalid"}
		}
		for _, ext := range entry.Extensions {
			if ext.Critical || ext.Id.String() == "2.5.29.29" {
				return source{URL: url, State: "invalid"}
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
func decide(card *Scan, sources []source, now time.Time) report {
	r := report{Verdict: "unknown", CheckedAt: stamp(now), Sources: sources}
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
