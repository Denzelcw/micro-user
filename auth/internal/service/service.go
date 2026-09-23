package service

import "github.com/rs/zerolog"

type AccountService struct {
	repo Repository
	log  *zerolog.Logger
}

func New(repo Repository, log *zerolog.Logger) *AccountService {
	return &AccountService{repo: repo, log: log}
}

type Repository interface{}
