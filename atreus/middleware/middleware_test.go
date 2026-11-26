package middleware

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/atreus-go/atreus/log"
	"github.com/atreus-go/atreus/middleware/auth"
	"github.com/atreus-go/atreus/middleware/validate"
	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/transport"
)

type fakeHeader map[string][]string

func (h fakeHeader) Get(key string) string {
	vals := h[strings.ToLower(key)]
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
func (h fakeHeader) Set(key, value string)      { h[strings.ToLower(key)] = []string{value} }
func (h fakeHeader) Add(key, value string)      { h[strings.ToLower(key)] = append(h[strings.ToLower(key)], value) }
func (h fakeHeader) Keys() []string             { return nil }
func (h fakeHeader) Values(key string) []string { return h[strings.ToLower(key)] }

type fakeTransport struct {
	op  string
	req fakeHeader
	rsp fakeHeader
}

func (f *fakeTransport) Kind() transport.Kind            { return transport.KindHTTP }
func (f *fakeTransport) Endpoint() string                { return "http://127.0.0.1:8000" }
func (f *fakeTransport) Operation() string               { return f.op }
func (f *fakeTransport) RequestHeader() transport.Header { return f.req }
func (f *fakeTransport) ReplyHeader() transport.Header   { return f.rsp }

type sampleValidatedReq struct {
	valid bool
}

func (r sampleValidatedReq) ValidateAll() error {
	if !r.valid {
		return errors.New("field name cannot be empty")
	}
	return nil
}

func TestDefaultServerRecoveryAndValidation(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(log.WithOutput(&buf), log.WithFormat(log.FormatJSON))

	chain := Chain(DefaultServer(logger)...)

	// 1. Validation failure returns 400 BadRequest before reaching handler.
	_, err := chain(func(ctx context.Context, req any) (any, error) {
		t.Fatal("handler should not be called on invalid request")
		return nil, nil
	})(context.Background(), sampleValidatedReq{valid: false})
	if kerrors.Code(err) != 400 || kerrors.Reason(err) != validate.ReasonValidatorFailed {
		t.Fatalf("expected 400 VALIDATOR_FAILED, got %v", err)
	}

	// 2. Panic inside handler is recovered with stack trace logged and 500 returned.
	_, err = chain(func(ctx context.Context, req any) (any, error) {
		panic("boom")
	})(context.Background(), sampleValidatedReq{valid: true})
	if kerrors.Code(err) != 500 {
		t.Fatalf("expected 500 from panic recovery, got %v", err)
	}
	if !strings.Contains(buf.String(), "panic recovered") || !strings.Contains(buf.String(), "boom") {
		t.Fatalf("expected panic stack trace in logs, got %s", buf.String())
	}
}

func TestAuthMiddleware(t *testing.T) {
	mw := auth.Server(
		auth.WithRequired(true),
		auth.WithSkipOperations("/public.Op"),
		auth.WithVerifier(func(ctx context.Context, token string) (*auth.Principal, error) {
			if token != "secret-token" {
				return nil, errors.New("expired token")
			}
			return &auth.Principal{Subject: "user-42", Claims: map[string]string{"role": "admin"}}, nil
		}),
	)

	newCtx := func(op, authHeader string) context.Context {
		hdr := fakeHeader{}
		if authHeader != "" {
			hdr.Set("authorization", authHeader)
		}
		return transport.NewServerContext(context.Background(), &fakeTransport{
			op:  op,
			req: hdr,
			rsp: fakeHeader{},
		})
	}

	// Skipped operation bypasses required auth.
	_, err := mw(func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})(newCtx("/public.Op", ""), nil)
	if err != nil {
		t.Fatalf("skipped op failed: %v", err)
	}

	// Missing header on protected op returns 401.
	_, err = mw(func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})(newCtx("/private.Op", ""), nil)
	if kerrors.Code(err) != 401 {
		t.Fatalf("expected 401 for missing token, got %v", err)
	}

	// Valid Bearer token populates Principal in context.
	_, err = mw(func(ctx context.Context, req any) (any, error) {
		p, ok := auth.FromContext(ctx)
		if !ok || p.Subject != "user-42" || p.Claims["role"] != "admin" {
			t.Fatalf("unexpected principal: %+v (ok=%v)", p, ok)
		}
		if auth.TokenFromContext(ctx) != "secret-token" {
			t.Fatalf("unexpected raw token: %q", auth.TokenFromContext(ctx))
		}
		return "ok", nil
	})(newCtx("/private.Op", "Bearer secret-token"), nil)
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
}
