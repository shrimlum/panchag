package api

import (
	"errors"

	"connectrpc.com/connect"
)

func (s *Server) connectErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if msg, ok := clientMessage(err); ok {
		return connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
	}
	s.logInternal(op, err)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

func (s *Server) connectRequestErr(err error) error {
	if msg, ok := clientMessage(err); ok {
		return connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
	}
	s.logInternal("request", err)
	return connect.NewError(connect.CodeInvalidArgument, errors.New("invalid request"))
}

func connectUnavailable(msg string) error {
	return connect.NewError(connect.CodeUnavailable, errors.New(msg))
}

func connectNotFound(msg string) error {
	return connect.NewError(connect.CodeNotFound, errors.New(msg))
}
