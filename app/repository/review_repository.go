package repository

import (
	"context"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ReviewRepository interface {
	Create(context.Context, *model.Review) (*model.Review, error)
	FindByRoom(context.Context, int, int, int) ([]model.Review, error)
	FindByID(context.Context, string) (*model.Review, error)
	Update(context.Context, string, int, int, string) error
	Delete(context.Context, string) error
	Reply(context.Context, string, string) error
	MarkHelpful(context.Context, string, int) error
	Summary(context.Context, int) (model.ReviewSummary, error)
}
type reviewRepository struct{ col *mongo.Collection }

func NewReviewRepository(db *mongo.Database) ReviewRepository {
	return &reviewRepository{col: db.Collection("reviews")}
}
func (r *reviewRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.col.Indexes().CreateMany(ctx, []mongo.IndexModel{{Keys: bson.D{{Key: "room_id", Value: 1}, {Key: "tenant_id", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_room_tenant")}, {Keys: bson.D{{Key: "room_id", Value: 1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("idx_room_reviews")}})
	return err
}
func (r *reviewRepository) Create(ctx context.Context, v *model.Review) (*model.Review, error) {
	v.ID = primitive.NewObjectID().Hex()
	v.CreatedAt = time.Now().UTC()
	v.UpdatedAt = v.CreatedAt
	_, err := r.col.InsertOne(ctx, v)
	if mongo.IsDuplicateKeyError(err) {
		return nil, ErrDuplicate
	}
	return v, err
}
func (r *reviewRepository) FindByRoom(ctx context.Context, roomID, limit, skip int) ([]model.Review, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	cur, err := r.col.Find(ctx, bson.M{"room_id": roomID}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit)).SetSkip(int64(skip)))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []model.Review{}
	err = cur.All(ctx, &out)
	return out, err
}
func (r *reviewRepository) FindByID(ctx context.Context, id string) (*model.Review, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrNotFound
	}
	var v model.Review
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&v)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	return &v, err
}
func (r *reviewRepository) Update(ctx context.Context, id string, roomID, tenantID int, comment string) error {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return ErrNotFound
	}
	res, e := r.col.UpdateOne(ctx, bson.M{"_id": oid, "room_id": roomID, "tenant_id": tenantID}, bson.M{"$set": bson.M{"comment": comment, "updated_at": time.Now().UTC()}})
	if e != nil {
		return e
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *reviewRepository) Delete(ctx context.Context, id string) error {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return ErrNotFound
	}
	res, e := r.col.DeleteOne(ctx, bson.M{"_id": oid})
	if e != nil {
		return e
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *reviewRepository) Reply(ctx context.Context, id, reply string) error {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return ErrNotFound
	}
	res, e := r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": bson.M{"reply": reply, "updated_at": time.Now().UTC()}})
	if e != nil {
		return e
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *reviewRepository) MarkHelpful(ctx context.Context, id string, userID int) error {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return ErrNotFound
	}
	res, e := r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$addToSet": bson.M{"helpful_by": userID}})
	if e != nil {
		return e
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *reviewRepository) Summary(ctx context.Context, roomID int) (model.ReviewSummary, error) {
	pipe := mongo.Pipeline{{{Key: "$match", Value: bson.M{"room_id": roomID}}}, {{Key: "$group", Value: bson.M{"_id": "$room_id", "average": bson.M{"$avg": "$rating"}, "count": bson.M{"$sum": 1}}}}}
	cur, e := r.col.Aggregate(ctx, pipe)
	if e != nil {
		return model.ReviewSummary{}, e
	}
	defer cur.Close(ctx)
	var rows []struct {
		Average float64 `bson:"average"`
		Count   int64   `bson:"count"`
	}
	if e = cur.All(ctx, &rows); e != nil {
		return model.ReviewSummary{}, e
	}
	if len(rows) == 0 {
		return model.ReviewSummary{}, nil
	}
	return model.ReviewSummary{Average: rows[0].Average, Count: rows[0].Count}, nil
}