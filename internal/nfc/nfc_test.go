package nfc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

type fake func(context.Context, string, any, any) error

func (f fake) Call(ctx context.Context, method string, args, out any) error {
	return f(ctx, method, args, out)
}

func TestExchange(t *testing.T) {
	cmd := []byte{0, 0xA4, 0, 0}
	reply := []byte{0x90, 0x00}
	f := fake(func(ctx context.Context, method string, args, out any) error {
		deadline, ok := ctx.Deadline()
		if method != "exchange" || !ok || time.Until(deadline) > 8*time.Second {
			t.Fatal("expected a bounded exchange")
		}
		raw, err := json.Marshal(args)
		if err != nil || string(raw) != `{"id":"7","data":"AKQAAA=="}` {
			t.Fatalf("unexpected APDU request %s", raw)
		}
		return json.Unmarshal([]byte(`{"data":"kAA="}`), out)
	})
	link := tag{ctx: t.Context(), host: f, id: "7"}
	if got := link.Exchange(cmd); !bytes.Equal(got, reply) {
		t.Fatal("status bytes lost")
	}
	if got := link.Exchange([]byte{0}); got != nil {
		t.Fatal("sent truncated command")
	}
}

func TestFailedOpenOnlySendsSessionID(t *testing.T) {
	var ids []string
	for _, status := range []string{"unsupported", "timeout", "disabled", "busy", "cancelled", "notPassport"} {
		var calls []string
		f := fake(func(ctx context.Context, method string, args, out any) error {
			req := args.(request)
			calls = append(calls, method)
			if req.Data != nil || req.ID == "" {
				t.Fatal("unexpected request")
			}
			if method == "open" {
				if slices.Contains(ids, req.ID) || req.Stage != "" {
					t.Fatal("session reused")
				}
				ids = append(ids, req.ID)
				return &mygo.NativeError{Code: status}
			}
			if req.ID != ids[len(ids)-1] || req.Stage != status {
				t.Fatal("mismatched cleanup")
			}
			return nil
		})
		scan, got := read(t.Context(), f, "E12345678", "900101", "300101", func(string) {})
		if scan != nil || got != status || !slices.Equal(calls, []string{"open", "close"}) {
			t.Fatal(got, calls)
		}
	}
}

func TestCancellationClosesPendingReader(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	closed := false
	f := fake(func(call context.Context, method string, args, out any) error {
		switch method {
		case "open":
			cancel()
			return call.Err()
		case "close":
			closed = true
			if call.Err() != nil {
				t.Fatal("cancelled context used for cleanup")
			}
		default:
			t.Fatal("unexpected call", method)
		}
		return nil
	})
	_, status := read(ctx, f, "E12345678", "900101", "300101", func(string) {})
	if status != "cancelled" || !closed {
		t.Fatal("reader still open")
	}
}

func TestInterruptedRead(t *testing.T) {
	for _, e := range []error{context.DeadlineExceeded, errors.New("private diagnostic")} {
		closed := false
		f := fake(func(ctx context.Context, method string, args, out any) error {
			if method == "exchange" {
				return e
			}
			if method == "close" {
				closed = true
			}
			return nil
		})
		scan, status := read(t.Context(), f, "E12345678", "900101", "300101", func(string) {})
		if scan != nil || status != code(e) || !closed {
			t.Fatal("failed exchange did not close the reader")
		}
	}
}

func TestInvalidInputNeverOpens(t *testing.T) {
	f := fake(func(context.Context, string, any, any) error { t.Fatal("unexpected native call"); return nil })
	if _, status := read(t.Context(), f, "E12345678", "010229", "300101", nil); status != "invalidInput" {
		t.Fatal(status)
	}
}
