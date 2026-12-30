package core

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

var endpoints = [...]string{
	"https://pkddownload1.icao.int/CRLs/CHN_CHN.crl",
	"https://pkddownload2.icao.int/CRLs/CHN.crl",
}

const maxCRL = 2 << 20

var client = &http.Client{
	Timeout:       12 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
}

func download(ctx context.Context, c *http.Client, url string) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Cache-Control", "no-cache")
	response, err := c.Do(req)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.ContentLength > maxCRL {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxCRL+1))
	if err != nil || len(raw) > maxCRL {
		return nil
	}
	return raw
}

func query(ctx context.Context, c *http.Client, card *Scan) report {
	a, err := trusted()
	if err != nil {
		return report{Verdict: "unknown", Reason: "trustError"}
	}
	var files [len(endpoints)][]byte
	var wg sync.WaitGroup
	for i, url := range endpoints {
		wg.Go(func() { files[i] = download(ctx, c, url) })
	}
	wg.Wait()
	now := time.Now()
	results := make([]source, len(files))
	for i, raw := range files {
		if len(raw) == 0 {
			results[i] = source{URL: endpoints[i], State: "unavailable"}
		} else {
			results[i] = a.inspect(endpoints[i], raw, now)
		}
	}
	return decide(card, results, now)
}

// Sources verifies the two public lists without accessing a passport.
func Sources() string { return query(context.Background(), client, nil).encode() }

// Check downloads both lists and performs the comparison only on the device.
func (s *Scan) Check() string {
	if s == nil || s.status != "ready" {
		return report{Verdict: "unknown", Reason: "untrusted"}.encode()
	}
	return query(context.Background(), client, s).encode()
}
