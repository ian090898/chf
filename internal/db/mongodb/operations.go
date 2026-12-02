package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/free5gc/chf/internal/db"
)

func chargingFilter(ueID string, ratingGroup uint32) bson.D {
	return bson.D{{Key: "ueId", Value: ueID}, {Key: "ratingGroup", Value: ratingGroup}}
}

func (s *store) GetQuota(ctx context.Context, ueID string, ratingGroup uint32) (db.Document, error) {
	opts := options.FindOne().SetCollation(ignoreCase)
	return readDocument(s.database.Collection(chargingCollection).FindOne(ctx, chargingFilter(ueID, ratingGroup), opts))
}

func (s *store) PutQuota(ctx context.Context, ueID string, ratingGroup uint32, expected, quota string) error {
	filter := append(chargingFilter(ueID, ratingGroup), bson.E{Key: "quota", Value: expected})
	result, err := s.database.Collection(chargingCollection).UpdateOne(ctx, filter,
		bson.M{"$set": bson.M{"quota": quota}}, options.Update().SetCollation(ignoreCase))
	if err == nil && result.MatchedCount == 0 {
		if _, getErr := s.GetQuota(ctx, ueID, ratingGroup); getErr != nil {
			return getErr
		}
		return db.ErrQuotaChanged
	}
	return err
}

func (s *store) GetTariff(ctx context.Context, ueID string, ratingGroup uint32) (db.Document, error) {
	return readDocument(s.database.Collection(chargingCollection).FindOne(ctx, chargingFilter(ueID, ratingGroup)))
}

func (s *store) ensureIndexes(ctx context.Context) error {
	keys := bson.D{{Key: "ueId", Value: 1}, {Key: "ratingGroup", Value: 1}}
	_, err := s.database.Collection(chargingCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: keys, Options: options.Index().SetName("chf_ue_rating_exact")},
		{Keys: keys, Options: options.Index().SetName("chf_ue_rating_ignore_case").SetCollation(ignoreCase)},
	})
	return err
}
