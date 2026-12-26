package syncer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"time"
)

const (
	samples = 4
	messageSize = 128
)

// pairLane preserves message boundaries. Stream adapters read one full frame.
// Only synthetic messages constructed here may be sent.
type pairLane struct {
	send func([]byte) error
	receive func(context.Context) ([]byte, error)
}

type pairResult struct {
	Handshake bool
	Delivered [2]int // indexed by sender
	Duplicates [2]int
	Payload string
	Timeout bool
}

func frame(tag string, from, seq int) []byte {
	p := make([]byte, messageSize)
	p[0], p[1] = byte(from), byte(seq)
	copy(p[2:], tag)
	return p
}

type received [2][samples]bool

func (seen *received) record(result *pairResult, tag string, from int, p []byte) error {
	if len(p) != messageSize || p[1] >= samples || !bytes.Equal(p, frame(tag, from, int(p[1]))) {
		return errors.New("unexpected pair message")
	}
	if seen[from][p[1]] {
		result.Duplicates[from]++
	} else {
		seen[from][p[1]] = true
		result.Delivered[from]++
	}
	return nil
}

func (r *pairResult) classify(err error) {
	var e net.Error
	r.Timeout = errors.Is(err, context.DeadlineExceeded) || errors.As(err, &e) && e.Timeout()
	switch {
	case !r.Handshake:
		r.Payload = "not attempted"
	case errors.Is(err, context.Canceled):
		r.Payload = "canceled"
	case err != nil && !r.Timeout:
		r.Payload = "failed"
	case r.Delivered == [2]int{samples, samples}:
		r.Payload = "complete"
	case r.Delivered == [2]int{}:
		r.Payload = "none"
	default:
		r.Payload = "partial"
	}
}

func framedLane(c net.Conn) pairLane {
	return pairLane{func(p []byte) error {
		n, err := c.Write(p)
		if err == nil && n != len(p) {
			return io.ErrShortWrite
		}
		return err
	}, func(ctx context.Context) ([]byte, error) {
		deadline, ok := ctx.Deadline()
		if !ok {
			return nil, context.DeadlineExceeded
		}
		if err := c.SetReadDeadline(deadline); err != nil {
			return nil, err
		}
		p := make([]byte, messageSize)
		_, err := io.ReadFull(c, p)
		return p, err
	}}
}

// Reserve checks both live participants, generation and enrollment on each
// send. The receiver has a fixed read ceiling even under duplicate traffic.
func (j PairJob) compare(open func(context.Context) ([2]pairLane, error)) (r pairResult, err error) {
	defer func() { r.classify(err) }()
	ctx := j.state.ctx
	lanes, err := open(ctx)
	if err != nil {
		return r, err
	}
	r.Handshake = true
	var seen received
	for from := range lanes {
		for seq := range samples {
			if _, err = j.Reserve(messageSize); err != nil {
				if ctx.Err() != nil {
					err = ctx.Err()
				}
				return r, err
			}
			if err = lanes[from].send(frame(j.ID(), from, seq)); err != nil {
				return r, err
			}
		}
		window, cancel := context.WithTimeout(ctx, time.Second)
		for range samples {
			p, readErr := lanes[1-from].receive(window)
			if readErr != nil {
				cancel()
				return r, readErr
			}
			if err = seen.record(&r, j.ID(), from, p); err != nil {
				cancel()
				return r, err
			}
		}
		cancel()
	}
	return r, nil
}
