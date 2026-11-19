package mongodb

import (
	"errors"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func IsNotFound(err error) bool {
	return errors.Is(err, mongo.ErrNoDocuments)
}
