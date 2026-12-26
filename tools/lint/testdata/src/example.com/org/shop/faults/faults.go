package faults

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

var ErrClosed = errors.New("the shop is closed")

type Text struct{ Reason string }

func allow(ctx context.Context) error           { return ctx.Err() }
func find(ctx context.Context) (int, error)     { return 0, ctx.Err() }
func why(ctx context.Context) (n, w, err error) { return nil, nil, ctx.Err() }
func use(...any)                                {}

func refused(ctx context.Context) error {
	if err := allow(ctx); err != nil { // want `a fault of allow is answered with ErrClosed; ask errors.Is for the refusal it means, and return any other error`
		return ErrClosed
	}
	if n, err := find(ctx); nil != err || n == 0 { // want `a fault of find is answered with ErrClosed`
		return fmt.Errorf("%w: today", ErrClosed)
	}
	return nil
}

func text(ctx context.Context) (t Text) {
	if err := allow(ctx); err != nil { // want `a fault of allow is kept as text; return the error, or say what it was`
		t.Reason = err.Error()
	}
	return t
}

func shown(ctx context.Context) string {
	if err := allow(ctx); err != nil {
		return "closed: " + err.Error()
	}
	return ""
}

func nothing(ctx context.Context) int {
	n, err := find(ctx)
	if err != nil { // want `a fault of find counts as nothing found; return the error, or say what it was`
		return 0
	}
	if m, err := find(ctx); err == nil && m > 0 { // want `a fault of find counts as nothing found`
		n += m
	}
	if m, err := find(ctx); err == nil { // want `a fault of find counts as nothing found`
		n += m
	} else {
		n--
	}
	return n
}

// A function that is held in a variable and uses a context asks, too.
func held(ctx context.Context) int {
	load := func(id int) (int, error) { return find(ctx) }
	twice := func(id int) (int, error) { return 2 * id, nil }
	n, err := load(1)
	if err != nil { // want `a fault of load counts as nothing found`
		n = 1
	}
	if m, err := twice(n); err == nil {
		n = m
	}
	return n
}

func looked(ctx context.Context) error {
	if err := allow(ctx); err != nil {
		return fmt.Errorf("opening: %w", err)
	}
	if err := allow(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			return ErrClosed
		}
		return err
	}
	if err := allow(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return ErrClosed
	}
	if err := allow(ctx); err != nil {
		use("closed", err)
		return ErrClosed
	}
	if _, err := find(ctx); err == nil {
		use("found")
	} else {
		return err
	}
	return nil
}

// What comes after the if, or came before it, looks at the error.
func around(ctx context.Context) error {
	n, err := find(ctx)
	if err != nil {
		n = 1
	}
	use(n)
	if err != nil {
		return err
	}
	n, err = find(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	if err == nil {
		use(n)
	}
	n, err = find(ctx)
	if err == nil {
		if n, err = find(ctx); err == nil && n == 0 {
			return nil
		}
	}
	if err == nil && n > 3 {
		err = errors.New("too many")
	}
	return err
}

func compared(ctx context.Context) int {
	n, err := find(ctx)
	if err == nil { // want `a fault of find counts as nothing found`
		n++
	}
	if err != nil {
		n--
	}
	return n
}

func bare(ctx context.Context) (n int, err error) {
	n, err = find(ctx)
	if err != nil {
		n = 1
	}
	return
}

// Whoever asked learns that it failed.
func another(ctx context.Context, before error) error {
	if err := allow(ctx); err != nil {
		return before
	}
	if err := allow(ctx); err != nil {
		panic("closed")
	}
	if err := allow(ctx); err != nil {
		os.Exit(1)
	}
	return nil
}

// One yes of several is enough, and the last call's error is the answer.
func either(ctx context.Context) error {
	if err := allow(ctx); err == nil {
		return nil
	}
	return allow(ctx)
}

// What is given to these is the caller's, and so is what they refuse.
func parsed(ctx context.Context, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, ErrClosed
	}
	if _, err := http.NewRequestWithContext(ctx, http.MethodGet, s, nil); err != nil {
		return 0, ErrClosed
	}
	return n, nil
}

// w says why there is nothing: an answer, beside the call's own error.
func reasons(ctx context.Context) error {
	_, w, err := why(ctx)
	if err != nil {
		return err
	}
	if w != nil {
		return ErrClosed
	}
	return nil
}
