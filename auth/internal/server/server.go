package server

import (
	authpb "contracts/auth/go"

	"github.com/rs/zerolog"
)

type Server struct {
	authpb.UnsafeAuthServer

	accountService AccountService
	log            *zerolog.Logger
}

func New(accountService AccountService, log *zerolog.Logger) *Server {
	return &Server{accountService: accountService, log: log}
}

type AccountService interface{}
