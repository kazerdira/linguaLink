package mongodb

import (
	"context"
	"log"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Stub implementations for other repositories
// These would be fully implemented similarly to userRepository

type languageProfileRepository struct {
	collection *mongo.Collection
}

func NewLanguageProfileRepository(db *mongo.Database) repository.LanguageProfileRepository {
	return &languageProfileRepository{collection: db.Collection("language_profiles")}
}

func (r *languageProfileRepository) Create(ctx context.Context, profile *entity.LanguageProfile) error {
	profile.ID = primitive.NewObjectID()
	profile.CreatedAt = time.Now()
	profile.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, profile)
	return err
}

func (r *languageProfileRepository) CreateMany(ctx context.Context, profiles []*entity.LanguageProfile) error {
	docs := make([]interface{}, len(profiles))
	for i, p := range profiles {
		p.ID = primitive.NewObjectID()
		p.CreatedAt = time.Now()
		p.UpdatedAt = time.Now()
		docs[i] = p
	}
	_, err := r.collection.InsertMany(ctx, docs)
	return err
}

func (r *languageProfileRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.LanguageProfile, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var profiles []*entity.LanguageProfile
	return profiles, cursor.All(ctx, &profiles)
}

func (r *languageProfileRepository) GetByUserIDAndCategory(ctx context.Context, userID primitive.ObjectID, category entity.LanguageCategory) ([]*entity.LanguageProfile, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID, "category": category})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var profiles []*entity.LanguageProfile
	return profiles, cursor.All(ctx, &profiles)
}

func (r *languageProfileRepository) GetByLanguageCode(ctx context.Context, langCode string, category entity.LanguageCategory, limit, offset int) ([]*entity.LanguageProfile, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"language_code": langCode, "category": category}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var profiles []*entity.LanguageProfile
	return profiles, cursor.All(ctx, &profiles)
}

func (r *languageProfileRepository) Update(ctx context.Context, profile *entity.LanguageProfile) error {
	profile.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": profile.ID}, profile)
	return err
}

func (r *languageProfileRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *languageProfileRepository) DeleteByUserID(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

// Chat repositories
type chatRepository struct {
	collection *mongo.Collection
}

func NewChatRepository(db *mongo.Database) repository.ChatRepository {
	return &chatRepository{collection: db.Collection("chats")}
}

func (r *chatRepository) Create(ctx context.Context, chat *entity.Chat) error {
	chat.ID = primitive.NewObjectID()
	chat.CreatedAt = time.Now()
	chat.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, chat)
	return err
}

func (r *chatRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&chat)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &chat, err
}

func (r *chatRepository) GetByConnectionID(ctx context.Context, connectionID primitive.ObjectID) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.collection.FindOne(ctx, bson.M{"connection_id": connectionID}).Decode(&chat)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &chat, err
}

func (r *chatRepository) GetByGroupID(ctx context.Context, groupID primitive.ObjectID) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.collection.FindOne(ctx, bson.M{"group_id": groupID}).Decode(&chat)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &chat, err
}

func (r *chatRepository) GetUserChats(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Chat, error) {
	opts := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "last_message_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"participants": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var chats []*entity.Chat
	return chats, cursor.All(ctx, &chats)
}

func (r *chatRepository) Update(ctx context.Context, chat *entity.Chat) error {
	chat.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": chat.ID}, chat)
	return err
}

func (r *chatRepository) UpdateLastMessage(ctx context.Context, chatID, messageID primitive.ObjectID, preview string, msgType entity.MessageType, pollID, eventID *primitive.ObjectID, isEdited bool) error {
	now := time.Now()
	setFields := bson.M{
		"last_message_id":        messageID,
		"last_message_at":        now,
		"last_message_text":      preview,
		"last_message_type":      msgType,
		"last_message_is_edited": isEdited,
		"updated_at":             now,
	}

	// Add poll/event IDs if present
	if pollID != nil {
		setFields["last_message_poll_id"] = pollID
	} else {
		setFields["last_message_poll_id"] = nil
	}
	if eventID != nil {
		setFields["last_message_event_id"] = eventID
	} else {
		setFields["last_message_event_id"] = nil
	}

	update := bson.M{"$set": setFields}
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": chatID}, update)
	return err
}

// UpdateLastMessageWithCount updates the last message and increments message count (for new messages)
func (r *chatRepository) UpdateLastMessageWithCount(ctx context.Context, chatID, messageID primitive.ObjectID, preview string) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": chatID},
		bson.M{"$set": bson.M{
			"last_message_id":        messageID,
			"last_message_at":        now,
			"last_message_text":      preview,
			"last_message_is_edited": false,
			"updated_at":             now,
		}, "$inc": bson.M{"message_count": 1}},
	)
	return err
}

func (r *chatRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *chatRepository) GetOneOnOneChat(ctx context.Context, user1ID, user2ID primitive.ObjectID) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.collection.FindOne(ctx, bson.M{
		"type":         entity.ChatTypeOneOnOne,
		"participants": bson.M{"$all": []primitive.ObjectID{user1ID, user2ID}},
	}).Decode(&chat)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &chat, err
}

func (r *chatRepository) AddParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": chatID},
		bson.M{"$addToSet": bson.M{"participants": userID}},
	)
	return err
}

func (r *chatRepository) RemoveParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": chatID},
		bson.M{"$pull": bson.M{"participants": userID}},
	)
	return err
}

// Chat Member repository
type chatMemberRepository struct {
	collection *mongo.Collection
}

func NewChatMemberRepository(db *mongo.Database) repository.ChatMemberRepository {
	return &chatMemberRepository{collection: db.Collection("chat_members")}
}

func (r *chatMemberRepository) Create(ctx context.Context, member *entity.ChatMember) error {
	member.ID = primitive.NewObjectID()
	_, err := r.collection.InsertOne(ctx, member)
	return err
}

func (r *chatMemberRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.ChatMember, error) {
	var member entity.ChatMember
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&member)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &member, err
}

func (r *chatMemberRepository) GetByChatAndUser(ctx context.Context, chatID, userID primitive.ObjectID) (*entity.ChatMember, error) {
	var member entity.ChatMember
	err := r.collection.FindOne(ctx, bson.M{"chat_id": chatID, "user_id": userID}).Decode(&member)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &member, err
}

func (r *chatMemberRepository) GetByChatID(ctx context.Context, chatID primitive.ObjectID) ([]*entity.ChatMember, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"chat_id": chatID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.ChatMember
	return members, cursor.All(ctx, &members)
}

func (r *chatMemberRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.ChatMember, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.ChatMember
	return members, cursor.All(ctx, &members)
}

func (r *chatMemberRepository) Update(ctx context.Context, member *entity.ChatMember) error {
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": member.ID}, member)
	return err
}

func (r *chatMemberRepository) UpdateUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID, count int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$set": bson.M{"unread_count": count}},
	)
	return err
}

func (r *chatMemberRepository) IncrementUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$inc": bson.M{"unread_count": 1}},
	)
	return err
}

func (r *chatMemberRepository) MarkAsRead(ctx context.Context, chatID, userID, messageID primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$set": bson.M{
			"last_read_message_id": messageID,
			"last_read_at":         now,
			"unread_count":         0,
		}},
	)
	return err
}

func (r *chatMemberRepository) Delete(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"chat_id": chatID, "user_id": userID})
	return err
}

func (r *chatMemberRepository) MuteChat(ctx context.Context, chatID, userID primitive.ObjectID, mutedUntil time.Time) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$set": bson.M{"muted_until": mutedUntil}},
	)
	return err
}

func (r *chatMemberRepository) UnmuteChat(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$unset": bson.M{"muted_until": ""}},
	)
	return err
}

func (r *chatMemberRepository) PinChat(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$set": bson.M{"is_pinned": true}},
	)
	return err
}

func (r *chatMemberRepository) UnpinChat(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "user_id": userID},
		bson.M{"$set": bson.M{"is_pinned": false}},
	)
	return err
}

// Message repository
type messageRepository struct {
	collection *mongo.Collection
}

func NewMessageRepository(db *mongo.Database) repository.MessageRepository {
	return &messageRepository{collection: db.Collection("messages")}
}

func (r *messageRepository) Create(ctx context.Context, message *entity.Message) error {
	message.ID = primitive.NewObjectID()
	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, message)
	return err
}

func (r *messageRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Message, error) {
	var message entity.Message
	err := r.collection.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&message)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &message, err
}

func (r *messageRepository) GetByChatID(ctx context.Context, chatID primitive.ObjectID, limit int, beforeID *primitive.ObjectID) ([]*entity.Message, error) {
	filter := bson.M{"chat_id": chatID, "deleted_at": nil}
	if beforeID != nil {
		filter["_id"] = bson.M{"$lt": beforeID}
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var messages []*entity.Message
	err = cursor.All(ctx, &messages)
	// Debug logging for edited messages
	for _, m := range messages {
		if m.EditedAt != nil {
			log.Printf("📤 [MessageRepo.GetByChatID] Returning edited message ID=%s, Content=%q, EditedAt=%v",
				m.ID.Hex(), m.Content, m.EditedAt)
		}
	}
	return messages, err
}

func (r *messageRepository) GetByChatIDAfter(ctx context.Context, chatID primitive.ObjectID, afterID primitive.ObjectID, limit int) ([]*entity.Message, error) {
	filter := bson.M{"chat_id": chatID, "_id": bson.M{"$gt": afterID}, "deleted_at": nil}
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: 1}}).
		SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var messages []*entity.Message
	return messages, cursor.All(ctx, &messages)
}

func (r *messageRepository) GetUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID, afterMessageID *primitive.ObjectID) (int64, error) {
	filter := bson.M{
		"chat_id":    chatID,
		"sender_id":  bson.M{"$ne": userID},
		"deleted_at": nil,
	}
	if afterMessageID != nil {
		filter["_id"] = bson.M{"$gt": afterMessageID}
	}
	return r.collection.CountDocuments(ctx, filter)
}

func (r *messageRepository) Update(ctx context.Context, message *entity.Message) error {
	message.UpdatedAt = time.Now()
	log.Printf("📝 [MessageRepo.Update] ID=%s, Content=%q, EditedAt=%v, EditCount=%d",
		message.ID.Hex(), message.Content, message.EditedAt, message.EditCount)
	result, err := r.collection.ReplaceOne(ctx, bson.M{"_id": message.ID}, message)
	if err != nil {
		log.Printf("❌ [MessageRepo.Update] Error: %v", err)
	} else {
		log.Printf("✅ [MessageRepo.Update] Matched=%d, Modified=%d", result.MatchedCount, result.ModifiedCount)
	}
	return err
}

func (r *messageRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.MessageStatus) error {
	update := bson.M{"$set": bson.M{"status": status, "updated_at": time.Now()}}
	if status == entity.MessageStatusDelivered {
		update["$set"].(bson.M)["delivered_at"] = time.Now()
	} else if status == entity.MessageStatusSeen {
		update["$set"].(bson.M)["seen_at"] = time.Now()
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

func (r *messageRepository) UpdateContent(ctx context.Context, id primitive.ObjectID, content string, editCount int) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"content":    content,
			"edited_at":  now,
			"edit_count": editCount,
			"updated_at": now,
		}},
	)
	return err
}

func (r *messageRepository) AddReaction(ctx context.Context, messageID, userID primitive.ObjectID, emoji string) error {
	// First remove existing reaction from this user
	r.RemoveReaction(ctx, messageID, userID)
	// Then add new reaction
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{"$push": bson.M{
			"reactions": entity.Reaction{UserID: userID, Emoji: emoji, CreatedAt: time.Now()},
		}},
	)
	return err
}

func (r *messageRepository) RemoveReaction(ctx context.Context, messageID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{"$pull": bson.M{"reactions": bson.M{"user_id": userID}}},
	)
	return err
}

func (r *messageRepository) PinMessage(ctx context.Context, messageID, pinnedBy primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{"$set": bson.M{
			"is_pinned":  true,
			"pinned_at":  now,
			"pinned_by":  pinnedBy,
			"updated_at": now,
		}},
	)
	return err
}

func (r *messageRepository) UnpinMessage(ctx context.Context, messageID primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{
			"$set":   bson.M{"is_pinned": false, "updated_at": now},
			"$unset": bson.M{"pinned_at": "", "pinned_by": ""},
		},
	)
	return err
}

func (r *messageRepository) GetPinnedMessages(ctx context.Context, chatID primitive.ObjectID) ([]*entity.Message, error) {
	filter := bson.M{
		"chat_id":    chatID,
		"is_pinned":  true,
		"deleted_at": nil,
	}
	opts := options.Find().SetSort(bson.D{{Key: "pinned_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*entity.Message
	if err = cursor.All(ctx, &messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *messageRepository) CountPinnedMessages(ctx context.Context, chatID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{
		"chat_id":    chatID,
		"is_pinned":  true,
		"deleted_at": nil,
	})
}

func (r *messageRepository) SoftDelete(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}},
	)
	return err
}

func (r *messageRepository) HardDelete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *messageRepository) MarkAsDelivered(ctx context.Context, messageIDs []primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateMany(ctx,
		bson.M{"_id": bson.M{"$in": messageIDs}},
		bson.M{"$set": bson.M{"status": entity.MessageStatusDelivered, "delivered_at": now, "updated_at": now}},
	)
	return err
}

func (r *messageRepository) MarkAsSeen(ctx context.Context, chatID, userID primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateMany(ctx,
		bson.M{
			"chat_id":   chatID,
			"sender_id": bson.M{"$ne": userID},
			"status":    bson.M{"$ne": entity.MessageStatusSeen},
		},
		bson.M{"$set": bson.M{"status": entity.MessageStatusSeen, "seen_at": now, "updated_at": now}},
	)
	return err
}

func (r *messageRepository) DeleteByChatID(ctx context.Context, chatID primitive.ObjectID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"chat_id": chatID})
	return err
}

func (r *messageRepository) Search(ctx context.Context, chatID primitive.ObjectID, query string, limit int) ([]*entity.Message, error) {
	filter := bson.M{
		"chat_id":    chatID,
		"content":    bson.M{"$regex": query, "$options": "i"},
		"deleted_at": nil,
	}
	opts := options.Find().SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var messages []*entity.Message
	return messages, cursor.All(ctx, &messages)
}

func (r *messageRepository) SearchGlobal(ctx context.Context, userID primitive.ObjectID, query string, limit int) ([]*entity.Message, error) {
	// This would need a join with chats where user is participant
	// For now, simplified implementation
	return nil, nil
}

func (r *messageRepository) CountByChatID(ctx context.Context, chatID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"chat_id": chatID, "deleted_at": nil})
}

func (r *messageRepository) HideForUser(ctx context.Context, messageID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{"$addToSet": bson.M{"hidden_for": userID}},
	)
	return err
}

// Starred message repository stub
type starredMessageRepository struct {
	collection *mongo.Collection
}

func NewStarredMessageRepository(db *mongo.Database) repository.StarredMessageRepository {
	return &starredMessageRepository{collection: db.Collection("starred_messages")}
}

func (r *starredMessageRepository) Create(ctx context.Context, userID, messageID primitive.ObjectID) error {
	_, err := r.collection.InsertOne(ctx, bson.M{
		"_id":        primitive.NewObjectID(),
		"user_id":    userID,
		"message_id": messageID,
		"created_at": time.Now(),
	})
	return err
}

func (r *starredMessageRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]primitive.ObjectID, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []struct {
		MessageID primitive.ObjectID `bson:"message_id"`
	}
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	ids := make([]primitive.ObjectID, len(results))
	for i, r := range results {
		ids[i] = r.MessageID
	}
	return ids, nil
}

func (r *starredMessageRepository) Delete(ctx context.Context, userID, messageID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID, "message_id": messageID})
	return err
}

func (r *starredMessageRepository) IsStarred(ctx context.Context, userID, messageID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"user_id": userID, "message_id": messageID})
	return count > 0, err
}
