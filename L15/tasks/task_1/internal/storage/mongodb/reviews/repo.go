package reviews

import (
	"context"
	"errors"
	"fmt"
	"time"

	"market/internal/model"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	collectionName = "reviews"
	fieldID        = "_id"
	fieldProductID = "product_id"
	fieldCreatedAt = "created_at"
	ascending      = 1
	descending     = -1
)

var errNotImplemented = errors.New("not implemented")

type document struct {
	ID        string    `bson:"_id"`
	ProductID int64     `bson:"product_id"`
	Author    string    `bson:"author"`
	Rating    int       `bson:"rating"`
	Comment   string    `bson:"comment"`
	CreatedAt time.Time `bson:"created_at"`
}

type Repo struct {
	collection *mongo.Collection
}

func New(db *mongo.Database) *Repo {
	return &Repo{collection: db.Collection(collectionName)}
}

func (r *Repo) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: fieldProductID, Value: ascending},
			{Key: fieldCreatedAt, Value: descending},
			{Key: fieldID, Value: descending},
		},
		Options: options.Index().SetName("idx_reviews_product_created"),
	})
	if err != nil {
		return fmt.Errorf("create reviews index: %w", err)
	}

	return nil
}

func newDocument(review *model.Review) document {
	return document{
		ID:        review.ID.String(),
		ProductID: review.ProductID,
		Author:    review.Author,
		Rating:    review.Rating,
		Comment:   review.Comment,
		CreatedAt: review.CreatedAt,
	}
}

func (d *document) review() (model.Review, error) {
	reviewID, err := uuid.Parse(d.ID)
	if err != nil {
		return model.Review{}, fmt.Errorf("review id %q: %w", d.ID, err)
	}

	return model.Review{
		ID:        reviewID,
		ProductID: d.ProductID,
		Author:    d.Author,
		Rating:    d.Rating,
		Comment:   d.Comment,
		CreatedAt: d.CreatedAt,
	}, nil
}
