// Package nfc adapts the platform's contactless reader to the Go passport reader.
package nfc

import (
	"context"
	"errors"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/jiayx/sealtrace/core"
)

var plugin = mygo.Native("passport")
var sequence atomic.Uint64

// Protect prevents app-switcher previews from disclosing the form.
func Protect() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = plugin.Call(ctx, "protect", nil, nil)
}

type caller interface {
	Call(context.Context, string, any, any) error
}

// The plugin only receives a session ID, raw APDUs and fixed status codes.
// The three MRZ fields and the decoded certificate stay in Go.
type request struct {
	ID    string `json:"id"`
	Data  []byte `json:"data,omitempty"`
	Stage string `json:"stage,omitempty"`
}
type response struct {
	Data []byte `json:"data"`
}

type tag struct {
	ctx      context.Context
	host     caller
	id       string
	progress func(string)
	err      error
}

func (t *tag) Exchange(command []byte) []byte {
	if t.err != nil || t.ctx.Err() != nil || len(command) < 4 || len(command) > 65544 {
		return nil
	}
	ctx, cancel := context.WithTimeout(t.ctx, 8*time.Second)
	defer cancel()
	var out response
	t.err = t.host.Call(ctx, "exchange", request{ID: t.id, Data: command}, &out)
	if t.err != nil || len(out.Data) < 2 || len(out.Data) > 65538 {
		return nil
	}
	return out.Data
}

func (t *tag) Progress(stage string) {
	if t.ctx.Err() != nil {
		return
	}
	t.progress(stage)
	if runtime.GOOS == "ios" {
		ctx, cancel := context.WithTimeout(t.ctx, time.Second)
		defer cancel()
		_ = t.host.Call(ctx, "progress", request{ID: t.id, Stage: stage}, nil)
	}
}

// Read runs on a worker. Always close the native session before using the network.
func Read(ctx context.Context, number, birth, expiry string, progress func(string)) (*core.Scan, string) {
	return read(ctx, plugin, number, birth, expiry, progress)
}

func read(parent context.Context, host caller, number, birth, expiry string, progress func(string)) (scan *core.Scan, status string) {
	if !core.ValidNumber(number) || !core.ValidDate(birth) || !core.ValidDate(expiry) {
		return nil, "invalidInput"
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		return nil, code(ctx.Err())
	}
	id := strconv.FormatUint(sequence.Add(1), 10)
	defer func() {
		// Calls to open/exchange may still be pending on a platform callback.
		// Use a fresh timeout so cancellation never strands a native session.
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		defer stop()
		_ = host.Call(cleanup, "close", request{ID: id, Stage: status}, nil)
	}()
	if err := host.Call(ctx, "open", request{ID: id}, nil); err != nil {
		return nil, code(err)
	}
	t := &tag{ctx: ctx, host: host, id: id, progress: progress}
	result := core.Read(t, number, birth, expiry)
	if ctx.Err() != nil {
		return nil, code(ctx.Err())
	}
	if t.err != nil {
		return nil, code(t.err)
	}
	if result.Status() != "ready" {
		return nil, result.Status()
	}
	return result, "ready"
}

func code(err error) string {
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, errors.ErrUnsupported) {
		return "unsupported"
	}
	if native, ok := errors.AsType[*mygo.NativeError](err); ok {
		switch native.Code {
		case "cancelled", "timeout", "busy", "unsupported", "disabled", "notPassport", "interrupted":
			return native.Code
		}
	}
	return "interrupted"
}
