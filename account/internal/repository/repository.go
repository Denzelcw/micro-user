package repository

import (
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type Repository struct {
	db  *gorm.DB
	log *zerolog.Logger
}

func NewRepository(db *gorm.DB, log *zerolog.Logger) *Repository {
	return &Repository{
		db:  db,
		log: log,
	}
}
