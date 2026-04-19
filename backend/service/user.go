package service

import (
	"context"
	"eth-sweeper/db"
	"eth-sweeper/model"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

// Marks

func (s *UserService) GetMarks(userID string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.Marks().Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var marks []model.UserMark
	if err := cursor.All(ctx, &marks); err != nil {
		return nil, err
	}

	addresses := make([]string, 0, len(marks))
	for _, m := range marks {
		addresses = append(addresses, m.Address)
	}
	return addresses, nil
}

func (s *UserService) SetMark(userID, address string, marked bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if marked {
		_, err := db.Marks().UpdateOne(
			ctx,
			bson.M{"user_id": userID, "address": address},
			bson.M{"$setOnInsert": bson.M{"user_id": userID, "address": address}},
			options.UpdateOne().SetUpsert(true),
		)
		return err
	}

	_, err := db.Marks().DeleteOne(ctx, bson.M{"user_id": userID, "address": address})
	return err
}

func (s *UserService) DeleteAllMarks(userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.Marks().DeleteMany(ctx, bson.M{"user_id": userID}); err != nil {
		return fmt.Errorf("failed to delete all marks: %w", err)
	}
	return nil
}

// Names

func (s *UserService) GetNames(userID string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.Names().Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var names []model.UserName
	if err := cursor.All(ctx, &names); err != nil {
		return nil, err
	}

	result := make(map[string]string, len(names))
	for _, n := range names {
		result[n.Address] = n.Name
	}
	return result, nil
}

func (s *UserService) SetName(userID, address, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if name == "" {
		_, err := db.Names().DeleteOne(ctx, bson.M{"user_id": userID, "address": address})
		return err
	}

	_, err := db.Names().UpdateOne(
		ctx,
		bson.M{"user_id": userID, "address": address},
		bson.M{"$set": bson.M{"user_id": userID, "address": address, "name": name}},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

// History

func (s *UserService) GetHistory(userID string) ([]model.UserHistoryEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.M{"timestamp": -1}).SetLimit(10)
	cursor, err := db.History().Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var entries []model.UserHistory
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, err
	}

	result := make([]model.UserHistoryEntry, 0, len(entries))
	for _, e := range entries {
		result = append(result, model.UserHistoryEntry{
			Address:   e.Address,
			Timestamp: e.Timestamp,
		})
	}
	return result, nil
}

func (s *UserService) AddHistory(userID, address string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Remove existing entry for this address (dedup)
	if _, err := db.History().DeleteMany(ctx, bson.M{"user_id": userID, "address": address}); err != nil {
		return fmt.Errorf("failed to delete existing history: %w", err)
	}

	_, err := db.History().InsertOne(ctx, model.UserHistory{
		UserID:    userID,
		Address:   address,
		Timestamp: time.Now().UnixMilli(),
	})
	return err
}
