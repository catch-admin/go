package tasks

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
)

func TestOutputCancelBlockedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		release := make(chan struct{})
		o := output{ctx: ctx, save: func(r io.Reader) error {
			<-release
			_, err := io.Copy(io.Discard, r)
			return err
		}}
		done := make(chan error, 1)
		go func() {
			_, err := o.Write([]byte("data"))
			done <- err
		}()
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("write: %v", err)
			}
		default:
			t.Error("write still blocked after cancellation")
		}
		close(release)
		if err := o.Close(); !errors.Is(err, context.Canceled) {
			t.Errorf("close: %v", err)
		}
	})
}

func TestOutputCancelBlockedRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		readDone := make(chan error, 1)
		o := output{ctx: ctx, save: func(r io.Reader) error {
			_, err := io.Copy(io.Discard, r)
			readDone <- err
			return err
		}}
		if _, err := o.Write([]byte("data")); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case err := <-readDone:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("read: %v", err)
			}
		default:
			t.Error("read still blocked after cancellation")
		}
		if err := o.Close(); !errors.Is(err, context.Canceled) {
			t.Errorf("close: %v", err)
		}
	})
}

func TestOutputSuccessfulClose(t *testing.T) {
	var dst bytes.Buffer
	o := output{ctx: t.Context(), save: func(r io.Reader) error {
		_, err := io.Copy(&dst, r)
		return err
	}}
	if _, err := o.Write([]byte("data")); err != nil {
		t.Fatal(err)
	}
	if err := o.Close(); err != nil {
		t.Fatal(err)
	}
	if dst.String() != "data" {
		t.Fatalf("got %q", dst.String())
	}
}
