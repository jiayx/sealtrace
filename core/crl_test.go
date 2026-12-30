package core

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

var snapshotTime = time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

func snapshot(t *testing.T) ([]byte, source) {
	t.Helper()
	raw, err := os.ReadFile("testdata/china-13834.crl")
	if err != nil {
		t.Fatal(err)
	}
	a, err := trusted()
	if err != nil {
		t.Fatal(err)
	}
	s := a.inspect(endpoints[0], raw, snapshotTime)
	if s.State != "verified" || s.Number != "13834" || s.Entries != 60 {
		t.Fatalf("unexpected list %+v, shared roots %d", s, len(a.roots))
	}
	return raw, s
}

func testScan(s source, serial *big.Int) *Scan {
	return &Scan{status: "ready", protocol: "PACE", serial: serial, issuer: s.list.RawIssuer,
		notBefore: snapshotTime.AddDate(-1, 0, 0), notAfter: snapshotTime.AddDate(3, 0, 0)}
}

func TestChinaSnapshot(t *testing.T) {
	raw, s := snapshot(t)
	a, _ := trusted()
	t.Logf("shared self-signed CSCAs %d, list %s, next %s", len(a.roots), s.Number, s.Next)
	if len(a.roots) < 2 {
		t.Fatal("missing historical keys")
	}
	serial, _ := new(big.Int).SetString("5CF050D7EC8F75FC", 16)
	got := decide(testScan(s, serial), []source{s, s}, snapshotTime)
	if got.Verdict != "revoked" || got.RevokedAt != "2026-11-29T14:27:54Z" || got.Serial != "5CF050D7EC8F75FC" {
		t.Fatal(got)
	}
	if got := decide(testScan(s, big.NewInt(123)), []source{{State: "unavailable"}, s}, snapshotTime); got.Verdict != "notListed" {
		t.Fatal(got)
	}
	if got := decide(nil, []source{s}, snapshotTime); got.Verdict != "sources" || got.Serial != "" {
		t.Fatal(got)
	}
	if got := a.inspect("", raw, s.list.NextUpdate); got.State != "expired" {
		t.Fatal(got)
	}
	if got := a.inspect("", raw, s.list.ThisUpdate.Add(-time.Second)); got.State != "future" {
		t.Fatal(got)
	}
	if got := a.inspect("", raw, s.list.ThisUpdate); got.State != "verified" {
		t.Fatal(got)
	}
	changed := bytes.Clone(raw)
	changed[len(changed)-1] ^= 1
	if got := a.inspect("", changed, snapshotTime); got.State != "badSignature" {
		t.Fatal(got)
	}
	for _, input := range [][]byte{nil, []byte("<html>error</html>"), raw[:24], append(bytes.Clone(raw), 0)} {
		if got := a.inspect("", input, snapshotTime); got.State != "invalid" {
			t.Fatal(got)
		}
	}
}

func TestUnknownIsNeverGreen(t *testing.T) {
	_, s := snapshot(t)
	for _, test := range []struct {
		name, reason string
		alter        func(*Scan, *source)
	}{
		{"unrelated issuer", "issuer", func(c *Scan, _ *source) { c.issuer = []byte{0x30, 0} }},
		{"no valid source", "noList", func(_ *Scan, s *source) { s.State = "expired" }},
		{"missing signature", "noList", func(_ *Scan, s *source) { s.State = "badSignature" }},
		{"read failure", "untrusted", func(c *Scan, _ *source) { c.status = "untrusted" }},
		{"expired certificate", "validity", func(c *Scan, _ *source) { c.notAfter = snapshotTime.Add(-time.Second) }},
		{"too new certificate", "predates", func(c *Scan, _ *source) { c.notBefore = snapshotTime.Add(-time.Hour) }},
		{"revoked issuer", "authorityRevoked", func(c *Scan, s *source) { c.issuerSerial = s.list.RevokedCertificateEntries[0].SerialNumber }},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := s
			card := testScan(src, big.NewInt(1))
			test.alter(card, &src)
			got := decide(card, []source{src}, snapshotTime)
			if got.Verdict != "unknown" || got.Reason != test.reason {
				t.Fatal(got)
			}
		})
	}
}

func TestMirrors(t *testing.T) {
	_, s := snapshot(t)
	newer := s
	newer.list = new(*s.list)
	newer.list.Number = big.NewInt(13835)
	newer.list.ThisUpdate = s.list.ThisUpdate.Add(time.Hour)
	newer.list.RawTBSRevocationList = []byte("different list")
	card := testScan(s, big.NewInt(1))
	for _, order := range [][]source{{s, newer}, {newer, s}} {
		if got := decide(card, order, snapshotTime); got.Selected != "13835" {
			t.Fatal(got)
		}
	}
	newer.list.Number = s.list.Number
	if got := decide(card, []source{s, newer}, snapshotTime); got.Reason != "conflict" {
		t.Fatal(got)
	}
	newer.list.Number = big.NewInt(13833)
	if got := decide(card, []source{newer, s}, snapshotTime); got.Reason != "conflict" {
		t.Fatal(got)
	}
}

func TestDownloads(t *testing.T) {
	raw, _ := snapshot(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/valid":
			w.Write(raw)
		case "/large":
			w.Write(make([]byte, maxCRL+1))
		case "/redirect":
			http.Redirect(w, r, "/valid", 302)
		default:
			http.Error(w, "no list", 500)
		}
	}))
	defer server.Close()
	for _, path := range []string{"/valid", "/large", "/redirect", "/error"} {
		got := download(t.Context(), client, server.URL+path)
		if (path == "/valid") != bytes.Equal(got, raw) {
			t.Fatal(path)
		}
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCertificateDataStaysOnDevice(t *testing.T) {
	raw, s := snapshot(t)
	card := testScan(s, big.NewInt(0x12345678))
	var mu sync.Mutex
	var urls []string
	transport := testTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.Body != nil ||
			len(req.Header) != 1 || req.Header.Get("Cache-Control") != "no-cache" {
			t.Error("unexpected outbound data")
		}
		mu.Lock()
		urls = append(urls, req.URL.String())
		mu.Unlock()
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})
	r := query(t.Context(), &http.Client{Transport: transport}, card)
	slices.Sort(urls)
	want := []string{"https://pkddownload1.icao.int/CRLs/CHN_CHN.crl", "https://pkddownload2.icao.int/CRLs/CHN.crl"}
	if !slices.Equal(urls, want) || r.Serial != "12345678" {
		t.Fatal("expected two fixed URLs and a local serial number")
	}
}

func TestLiveMirrors(t *testing.T) {
	if os.Getenv("SEALTRACE_LIVE") != "1" {
		t.Skip("opt in to contact the ICAO mirrors")
	}
	var result report
	if err := json.Unmarshal([]byte(Sources()), &result); err != nil {
		t.Fatal(err)
	}
	t.Log(result.encode())
	if result.Verdict != "sources" || len(result.Sources) != 2 || slices.ContainsFunc(result.Sources, func(s source) bool { return s.State != "verified" }) {
		t.Fatal("offline, expired or unverified ICAO mirror")
	}
}
