package main

import "context"

type fakeMailer struct {
	sent []message
	err  error
}

func (f *fakeMailer) send(_ context.Context, m message) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}
