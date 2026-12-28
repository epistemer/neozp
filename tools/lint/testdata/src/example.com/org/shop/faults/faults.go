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

type row struct{}

func (row) Scan(...any) error { return nil }

type shelf struct{}

func (shelf) QueryRow(context.Context, string) row { return row{} }
func (shelf) In(context.Context) shelf             { return shelf{} }
func (shelf) Parse(string) error                   { return nil }

// The error is looked at only where no fault gets to.
func later(ctx context.Context, extra bool) error {
	err := allow(ctx)
	if err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	if extra {
		err = allow(ctx)
	}
	return err
}

func laterBare(ctx context.Context) (n int, err error) {
	n, err = find(ctx)
	if err != nil { // want `a fault of find is answered with ErrClosed`
		return 0, ErrClosed
	}
	return
}

// Some faults go on from here, and the return hands them on.
func laterStill(ctx context.Context, open bool) error {
	err := allow(ctx)
	if err != nil && !open {
		return ErrClosed
	}
	for range 3 {
		if err = allow(ctx); err != nil {
			if open {
				break
			}
			return ErrClosed
		}
	}
	return err
}

// The bare return is the literal's own.
func closureBare(ctx context.Context) (err error) {
	n, err := find(ctx)
	if err != nil { // want `a fault of find counts as nothing found`
		n = 1
	}
	defer func() {
		if n == 0 {
			return
		}
		use(n)
	}()
	return nil
}

func known(ctx context.Context) error {
	err := allow(ctx)
	ok := err == nil
	if err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	use(ok)
	return nil
}

// Any of the calls that the error may come from.
func branches(ctx context.Context, raw string) error {
	var err error
	if raw == "" {
		err = allow(ctx)
	} else {
		_, err = strconv.Atoi(raw)
	}
	if err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	return nil
}

func dealtWith(ctx context.Context, raw string) error {
	var err error
	if raw == "" {
		if err = allow(ctx); err != nil {
			return err
		}
	} else {
		_, err = strconv.Atoi(raw)
	}
	if err != nil {
		return ErrClosed
	}
	return nil
}

func elseIf(ctx context.Context, ok bool, raw string) error {
	err := allow(ctx)
	if ok {
		use(1)
	} else if _, err = strconv.Atoi(raw); err != nil {
		return ErrClosed
	}
	if err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	return nil
}

func elseIfAsks(ctx context.Context, ok bool) error {
	err := allow(ctx)
	if ok {
		use(1)
	} else if _, err = find(ctx); err != nil {
		return err
	}
	if err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	return nil
}

// To write over an error is not to look at it.
func overwritten(ctx context.Context) error {
	if err := allow(ctx); err != nil { // want `a fault of allow is answered with ErrClosed`
		err = nil
		return ErrClosed
	}
	if err := allow(ctx); err != nil { // want `a fault of allow is answered with ErrClosed`
		err = ErrClosed
		return err
	}
	n, err := find(ctx)
	if err != nil { // want `a fault of find is answered with ErrClosed`
		if n, err = strconv.Atoi("1"); err != nil {
			return ErrClosed
		}
	}
	if n, err = find(ctx); err != nil {
		if n, err = find(ctx); err != nil {
			return err
		}
	}
	if err := allow(ctx); err != nil {
		err = fmt.Errorf("opening: %w", err)
		return err
	}
	use(n)
	return nil
}

// A row asks when it is read, whatever its Scan is given.
func scanned(ctx context.Context, s shelf) error {
	var n int
	if err := s.QueryRow(ctx, "select 1").Scan(&n); err != nil { // want `a fault of row.Scan is answered with ErrClosed`
		return ErrClosed
	}
	if err := s.In(ctx).Parse("1"); err != nil {
		return ErrClosed
	}
	return nil
}

// Compared where it is made, an error can't be looked at.
func unnamed(ctx context.Context) error {
	if allow(ctx) != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	}
	if allow(ctx) == nil { // want `a fault of allow counts as nothing found`
		use(1)
	}
	if allow(ctx) == nil {
		return nil
	}
	return allow(ctx)
}

// A return that names nothing gives the caller what the named error holds.
func bareInside(ctx context.Context) (n int, err error) {
	n, err = find(ctx)
	if err != nil {
		return
	}
	if err = allow(ctx); err == nil {
		n++
	} else {
		return
	}
	if err = allow(ctx); err != nil {
		if cerr := allow(ctx); cerr != nil {
			return // the first error
		}
	}
	if cerr := allow(ctx); cerr != nil {
		err = fmt.Errorf("closing %d", n)
		return
	}
	if err = allow(ctx); err != nil { // want `a fault of allow is answered with ErrClosed`
		err = ErrClosed
		return
	}
	err = nil
	if m, ferr := find(ctx); ferr != nil { // want `a fault of find counts as nothing found`
		n += m
		return
	}
	if m, err := find(ctx); err == nil { // want `a fault of find counts as nothing found`
		n += m
	}
	n++
	return
}

// Taken back in an if of its own, an error is still one after it.
func clearedOnce(ctx context.Context) error {
	err := allow(ctx)
	if errors.Is(err, ErrClosed) {
		err = nil
	}
	if err != nil {
		if cerr := allow(ctx); cerr != nil {
			return err
		}
		return err
	}
	if cerr := allow(ctx); cerr != nil { // want `a fault of allow is answered with ErrClosed`
		err = ErrClosed
		return err
	}
	return nil
}

// A fault that a second question keeps out of the if is looked at in the else.
func otherBranch(ctx context.Context, some bool) error {
	if err := allow(ctx); err != nil && ctx.Err() != nil {
		return ErrClosed
	} else if err != nil {
		return err
	}
	if err := allow(ctx); err == nil || some {
		if err != nil {
			return err
		}
	} else {
		return ErrClosed
	}
	if err := allow(ctx); err != nil && some { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	} else if err != nil {
		use(some)
	}
	if err := allow(ctx); err != nil { // want `a fault of allow is answered with ErrClosed`
		return ErrClosed
	} else {
		use(err)
	}
	return nil
}

// Behind a !, != asks what == does.
func turned(ctx context.Context) error {
	if n, err := find(ctx); !(err == nil && n > 0) {
		if err != nil {
			return err
		}
		return ErrClosed
	}
	if err := allow(ctx); !(err != nil) {
		use(1)
	} else {
		return err
	}
	if n, err := find(ctx); !(err == nil && n > 0) { // want `a fault of find is answered with ErrClosed`
		return ErrClosed
	}
	if n, err := find(ctx); !(err != nil || n == 0) { // want `a fault of find counts as nothing found`
		use(n)
	}
	if n, err := find(ctx); !!(err != nil) { // want `a fault of find is answered with ErrClosed`
		use(n)
		return ErrClosed
	}
	return nil
}

// What a function is given, or a loop reads, is not nil where an if before it took
// one of its errors away.
func givenBefore(ctx context.Context, before error, all []error) error {
	if errors.Is(before, context.Canceled) {
		before = nil
	}
	if before != nil {
		if cerr := allow(ctx); cerr != nil {
			return before
		}
	}
	for _, one := range all {
		if errors.Is(one, context.Canceled) {
			one = nil
		}
		if cerr := allow(ctx); cerr != nil {
			return one
		}
	}
	return nil
}

// These begin as nil, and nobody gives them more.
func beginsNil(ctx context.Context, some bool) (first error) {
	var err error
	if some {
		err = nil
	}
	if cerr := allow(ctx); cerr != nil { // want `a fault of allow counts as nothing found`
		return err
	}
	if some {
		first = nil
	}
	if cerr := allow(ctx); cerr != nil { // want `a fault of allow counts as nothing found`
		return first
	}
	return nil
}
