package mongodb

import (
	"context"

	"github.com/nicolasgmp/payment-api/internal/payment"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoDBRepository struct {
	conn *mongo.Client
}

func NewMongoDBRepository(conn *mongo.Client) *MongoDBRepository {
	return &MongoDBRepository{conn: conn}
}

func (m *MongoDBRepository) Save(ctx context.Context, payment *payment.Payment) error {
	collection := m.conn.Database("payment").Collection("payments")

	_, err := collection.InsertOne(ctx, payment)
	if err != nil {
		return err
	}

	return nil
}

func (m *MongoDBRepository) FindAll(ctx context.Context) ([]payment.Payment, error) {
	collection := m.conn.Database("payment").Collection("payments")

	cursor, err := collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var payments []payment.Payment

	if err := cursor.All(ctx, &payments); err != nil {
		return nil, err
	}

	return payments, nil
}

func (m *MongoDBRepository) FindByFilter(ctx context.Context, filter *payment.FindPaymentFilter) ([]payment.Payment, error) {
	collection := m.conn.Database("payment").Collection("payments")

	query := bson.M{}
	if filter.ID != nil {
		query["_id"] = *filter.ID
	}

	if filter.Status != nil {
		query["status"] = *filter.Status
	}

	if filter.Currency != nil {
		query["currency"] = *filter.Currency
	}

	if filter.MinAmount != nil {
		query["amount"] = bson.M{
			"$gte": *filter.MinAmount,
		}
	}

	if filter.MaxAmount != nil {
		query["amount"] = bson.M{
			"$lte": *filter.MaxAmount,
		}
	}

	cursor, err := collection.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var payments []payment.Payment
	if err := cursor.All(ctx, &payments); err != nil {
		return nil, err
	}

	return payments, nil
}
