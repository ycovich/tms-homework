package model

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID        uuid.UUID
	ProductID int64
	Author    string
	Rating    int
	Comment   string
	CreatedAt time.Time
}
