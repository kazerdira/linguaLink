package mongodb

import (
	"context"
	"fmt"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Group Repository
type groupRepository struct {
	collection *mongo.Collection
}

func NewGroupRepository(db *mongo.Database) repository.GroupRepository {
	return &groupRepository{collection: db.Collection("groups")}
}

func (r *groupRepository) Create(ctx context.Context, group *entity.Group) error {
	group.ID = primitive.NewObjectID()
	group.CreatedAt = time.Now()
	group.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, group)
	return err
}

func (r *groupRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Group, error) {
	var group entity.Group
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&group)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &group, err
}

func (r *groupRepository) GetByHandle(ctx context.Context, handle string) (*entity.Group, error) {
	var group entity.Group
	err := r.collection.FindOne(ctx, bson.M{"handle": handle}).Decode(&group)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &group, err
}

func (r *groupRepository) GetByInviteCode(ctx context.Context, code string) (*entity.Group, error) {
	var group entity.Group
	err := r.collection.FindOne(ctx, bson.M{"invite_code": code}).Decode(&group)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &group, err
}

func (r *groupRepository) GetByCreator(ctx context.Context, creatorID primitive.ObjectID, limit, offset int) ([]*entity.Group, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"created_by": creatorID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var groups []*entity.Group
	return groups, cursor.All(ctx, &groups)
}

func (r *groupRepository) GetPublicGroups(ctx context.Context, langCode string, limit, offset int) ([]*entity.Group, error) {
	filter := bson.M{"is_public": true}
	if langCode != "" {
		filter["language_focus"] = langCode
	}
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "member_count", Value: -1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var groups []*entity.Group
	return groups, cursor.All(ctx, &groups)
}

func (r *groupRepository) SearchGroups(ctx context.Context, query string, limit, offset int) ([]*entity.Group, error) {
	filter := bson.M{
		"is_public": true,
		"$or": []bson.M{
			{"name": bson.M{"$regex": query, "$options": "i"}},
			{"handle": bson.M{"$regex": query, "$options": "i"}},
			{"description": bson.M{"$regex": query, "$options": "i"}},
		},
	}
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.M{"member_count": -1})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var groups []*entity.Group
	return groups, cursor.All(ctx, &groups)
}

func (r *groupRepository) Update(ctx context.Context, group *entity.Group) error {
	group.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": group.ID}, group)
	return err
}

func (r *groupRepository) UpdateMemberCount(ctx context.Context, id primitive.ObjectID, delta int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"member_count": delta}, "$set": bson.M{"updated_at": time.Now()}},
	)
	return err
}

func (r *groupRepository) UpdateSettings(ctx context.Context, id primitive.ObjectID, settings entity.GroupSettings) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"settings": settings, "updated_at": time.Now()}},
	)
	return err
}

func (r *groupRepository) UpdateInviteCode(ctx context.Context, id primitive.ObjectID, code string, expiry *primitive.DateTime) error {
	update := bson.M{"$set": bson.M{"invite_code": code, "updated_at": time.Now()}}
	if expiry != nil {
		update["$set"].(bson.M)["invite_code_expires"] = expiry
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

func (r *groupRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// Group Member Repository
type groupMemberRepository struct {
	collection *mongo.Collection
}

func NewGroupMemberRepository(db *mongo.Database) repository.GroupMemberRepository {
	return &groupMemberRepository{collection: db.Collection("group_members")}
}

func (r *groupMemberRepository) Create(ctx context.Context, member *entity.GroupMember) error {
	member.ID = primitive.NewObjectID()
	_, err := r.collection.InsertOne(ctx, member)
	return err
}

func (r *groupMemberRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupMember, error) {
	var member entity.GroupMember
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&member)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &member, err
}

func (r *groupMemberRepository) GetByGroupAndUser(ctx context.Context, groupID, userID primitive.ObjectID) (*entity.GroupMember, error) {
	println("🔍 DB GetByGroupAndUser: groupID=", groupID.Hex(), "userID=", userID.Hex())
	var member entity.GroupMember
	filter := bson.M{"group_id": groupID, "user_id": userID}
	println("🔍 DB Query filter:", fmt.Sprintf("%+v", filter))
	err := r.collection.FindOne(ctx, filter).Decode(&member)
	if err == mongo.ErrNoDocuments {
		println("❌ DB GetByGroupAndUser: No documents found")
		return nil, nil
	}
	if err != nil {
		println("❌ DB GetByGroupAndUser: Error:", err.Error())
	} else {
		println("✅ DB GetByGroupAndUser: Found member with ID:", member.ID.Hex())
	}
	return &member, err
}

func (r *groupMemberRepository) GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupMember, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"group_id": groupID, "is_banned": false}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.GroupMember
	return members, cursor.All(ctx, &members)
}

func (r *groupMemberRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.GroupMember, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID, "is_banned": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.GroupMember
	return members, cursor.All(ctx, &members)
}

func (r *groupMemberRepository) GetAdminsByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupMember, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"group_id":  groupID,
		"is_banned": false,
		"role":      bson.M{"$in": []entity.GroupRole{entity.GroupRoleCreator, entity.GroupRoleAdmin}},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.GroupMember
	return members, cursor.All(ctx, &members)
}

func (r *groupMemberRepository) GetModeratorsByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupMember, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"group_id":  groupID,
		"is_banned": false,
		"role":      bson.M{"$in": []entity.GroupRole{entity.GroupRoleCreator, entity.GroupRoleAdmin, entity.GroupRoleModerator}},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []*entity.GroupMember
	return members, cursor.All(ctx, &members)
}

func (r *groupMemberRepository) IsMember(ctx context.Context, groupID, userID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"group_id": groupID, "user_id": userID, "is_banned": false})
	return count > 0, err
}

func (r *groupMemberRepository) CountByGroupID(ctx context.Context, groupID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"group_id": groupID, "is_banned": false})
}

func (r *groupMemberRepository) Update(ctx context.Context, member *entity.GroupMember) error {
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": member.ID}, member)
	return err
}

func (r *groupMemberRepository) UpdateRole(ctx context.Context, groupID, userID primitive.ObjectID, role entity.GroupRole) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"group_id": groupID, "user_id": userID},
		bson.M{"$set": bson.M{"role": role}},
	)
	return err
}

func (r *groupMemberRepository) UpdateNotificationPref(ctx context.Context, groupID, userID primitive.ObjectID, pref entity.NotificationPref) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"group_id": groupID, "user_id": userID},
		bson.M{"$set": bson.M{"notification_preference": pref}},
	)
	return err
}

func (r *groupMemberRepository) AddStrike(ctx context.Context, groupID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"group_id": groupID, "user_id": userID},
		bson.M{"$inc": bson.M{"strikes": 1}},
	)
	return err
}

func (r *groupMemberRepository) Ban(ctx context.Context, groupID, userID, bannedBy primitive.ObjectID, reason string) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"group_id": groupID, "user_id": userID},
		bson.M{"$set": bson.M{
			"is_banned":  true,
			"banned_at":  now,
			"banned_by":  bannedBy,
			"ban_reason": reason,
		}},
	)
	return err
}

func (r *groupMemberRepository) Unban(ctx context.Context, groupID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"group_id": groupID, "user_id": userID},
		bson.M{"$set": bson.M{
			"is_banned":  false,
			"banned_at":  nil,
			"banned_by":  nil,
			"ban_reason": "",
		}},
	)
	return err
}

func (r *groupMemberRepository) Delete(ctx context.Context, groupID, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"group_id": groupID, "user_id": userID})
	return err
}

func (r *groupMemberRepository) DeleteByGroupID(ctx context.Context, groupID primitive.ObjectID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"group_id": groupID})
	return err
}

// Group Join Request, Poll, Event repositories - simplified stubs
type groupJoinRequestRepository struct {
	collection *mongo.Collection
}

func NewGroupJoinRequestRepository(db *mongo.Database) repository.GroupJoinRequestRepository {
	return &groupJoinRequestRepository{collection: db.Collection("group_join_requests")}
}

func (r *groupJoinRequestRepository) Create(ctx context.Context, request *entity.GroupJoinRequest) error {
	request.ID = primitive.NewObjectID()
	request.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, request)
	return err
}

func (r *groupJoinRequestRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupJoinRequest, error) {
	var request entity.GroupJoinRequest
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

func (r *groupJoinRequestRepository) GetPendingByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupJoinRequest, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"group_id": groupID, "status": entity.JoinRequestStatusPending}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var requests []*entity.GroupJoinRequest
	return requests, cursor.All(ctx, &requests)
}

func (r *groupJoinRequestRepository) GetByGroupAndUser(ctx context.Context, groupID, userID primitive.ObjectID) (*entity.GroupJoinRequest, error) {
	var request entity.GroupJoinRequest
	err := r.collection.FindOne(ctx, bson.M{"group_id": groupID, "user_id": userID}).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

func (r *groupJoinRequestRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.JoinRequestStatus, reviewedBy primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": status, "reviewed_by": reviewedBy, "reviewed_at": now}},
	)
	return err
}

func (r *groupJoinRequestRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *groupJoinRequestRepository) CountPendingByGroupID(ctx context.Context, groupID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"group_id": groupID, "status": entity.JoinRequestStatusPending})
}

// GroupPoll Repository Implementation
type groupPollRepository struct{ collection *mongo.Collection }

func NewGroupPollRepository(db *mongo.Database) repository.GroupPollRepository {
	return &groupPollRepository{collection: db.Collection("group_polls")}
}

func (r *groupPollRepository) Create(ctx context.Context, poll *entity.GroupPoll) error {
	poll.CreatedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, poll)
	if err != nil {
		return err
	}
	poll.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *groupPollRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupPoll, error) {
	var poll entity.GroupPoll
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (r *groupPollRepository) GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupPoll, error) {
	opts := options.Find().SetLimit(int64(limit)).SetSkip(int64(offset)).SetSort(bson.M{"created_at": -1})
	cursor, err := r.collection.Find(ctx, bson.M{"group_id": groupID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var polls []*entity.GroupPoll
	if err := cursor.All(ctx, &polls); err != nil {
		return nil, err
	}
	return polls, nil
}

func (r *groupPollRepository) GetActiveByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupPoll, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"group_id": groupID,
		"status":   entity.PollStatusActive,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var polls []*entity.GroupPoll
	if err := cursor.All(ctx, &polls); err != nil {
		return nil, err
	}
	return polls, nil
}

func (r *groupPollRepository) Update(ctx context.Context, poll *entity.GroupPoll) error {
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": poll.ID}, poll)
	return err
}

func (r *groupPollRepository) Close(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": entity.PollStatusClosed}},
	)
	return err
}

func (r *groupPollRepository) IncrementVote(ctx context.Context, pollID primitive.ObjectID, optionIndex int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": pollID},
		bson.M{"$inc": bson.M{"options." + string(rune(optionIndex+'0')) + ".votes": 1}},
	)
	return err
}

func (r *groupPollRepository) DecrementVote(ctx context.Context, pollID primitive.ObjectID, optionIndex int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": pollID},
		bson.M{"$inc": bson.M{"options." + string(rune(optionIndex+'0')) + ".votes": -1}},
	)
	return err
}

func (r *groupPollRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// PollVote Repository Implementation
type pollVoteRepository struct{ collection *mongo.Collection }

func NewPollVoteRepository(db *mongo.Database) repository.PollVoteRepository {
	return &pollVoteRepository{collection: db.Collection("poll_votes")}
}

func (r *pollVoteRepository) Create(ctx context.Context, vote *entity.PollVote) error {
	vote.VotedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, vote)
	if err != nil {
		return err
	}
	vote.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *pollVoteRepository) GetByPollAndUser(ctx context.Context, pollID, userID primitive.ObjectID) (*entity.PollVote, error) {
	var vote entity.PollVote
	err := r.collection.FindOne(ctx, bson.M{
		"poll_id": pollID,
		"user_id": userID,
	}).Decode(&vote)
	if err != nil {
		return nil, err
	}
	return &vote, nil
}

func (r *pollVoteRepository) GetByPollID(ctx context.Context, pollID primitive.ObjectID) ([]*entity.PollVote, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"poll_id": pollID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var votes []*entity.PollVote
	if err := cursor.All(ctx, &votes); err != nil {
		return nil, err
	}
	return votes, nil
}

func (r *pollVoteRepository) Update(ctx context.Context, vote *entity.PollVote) error {
	vote.VotedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": vote.ID}, vote)
	return err
}

func (r *pollVoteRepository) Delete(ctx context.Context, pollID, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{
		"poll_id": pollID,
		"user_id": userID,
	})
	return err
}

func (r *pollVoteRepository) CountByPollID(ctx context.Context, pollID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"poll_id": pollID})
}

// GroupEvent Repository Implementation
type groupEventRepository struct{ collection *mongo.Collection }

func NewGroupEventRepository(db *mongo.Database) repository.GroupEventRepository {
	return &groupEventRepository{collection: db.Collection("group_events")}
}

func (r *groupEventRepository) Create(ctx context.Context, event *entity.GroupEvent) error {
	event.CreatedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, event)
	if err != nil {
		return err
	}
	event.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *groupEventRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupEvent, error) {
	var event entity.GroupEvent
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *groupEventRepository) GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupEvent, error) {
	opts := options.Find().SetLimit(int64(limit)).SetSkip(int64(offset)).SetSort(bson.M{"scheduled_time": -1})
	cursor, err := r.collection.Find(ctx, bson.M{"group_id": groupID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []*entity.GroupEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *groupEventRepository) GetUpcomingByGroupID(ctx context.Context, groupID primitive.ObjectID, limit int) ([]*entity.GroupEvent, error) {
	opts := options.Find().SetLimit(int64(limit)).SetSort(bson.M{"scheduled_time": 1})
	cursor, err := r.collection.Find(ctx, bson.M{
		"group_id":       groupID,
		"scheduled_time": bson.M{"$gt": time.Now()},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []*entity.GroupEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *groupEventRepository) Update(ctx context.Context, event *entity.GroupEvent) error {
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": event.ID}, event)
	return err
}

func (r *groupEventRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// EventRSVP Repository Implementation
type eventRSVPRepository struct{ collection *mongo.Collection }

func NewEventRSVPRepository(db *mongo.Database) repository.EventRSVPRepository {
	return &eventRSVPRepository{collection: db.Collection("event_rsvps")}
}

func (r *eventRSVPRepository) Create(ctx context.Context, rsvp *entity.EventRSVP) error {
	rsvp.RespondedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, rsvp)
	if err != nil {
		return err
	}
	rsvp.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *eventRSVPRepository) GetByEventAndUser(ctx context.Context, eventID, userID primitive.ObjectID) (*entity.EventRSVP, error) {
	var rsvp entity.EventRSVP
	err := r.collection.FindOne(ctx, bson.M{
		"event_id": eventID,
		"user_id":  userID,
	}).Decode(&rsvp)
	if err != nil {
		return nil, err
	}
	return &rsvp, nil
}

func (r *eventRSVPRepository) GetByEventID(ctx context.Context, eventID primitive.ObjectID) ([]*entity.EventRSVP, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"event_id": eventID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rsvps []*entity.EventRSVP
	if err := cursor.All(ctx, &rsvps); err != nil {
		return nil, err
	}
	return rsvps, nil
}

func (r *eventRSVPRepository) GetGoingByEventID(ctx context.Context, eventID primitive.ObjectID) ([]*entity.EventRSVP, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"event_id": eventID,
		"status":   entity.RSVPGoing,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rsvps []*entity.EventRSVP
	if err := cursor.All(ctx, &rsvps); err != nil {
		return nil, err
	}
	return rsvps, nil
}

func (r *eventRSVPRepository) Update(ctx context.Context, rsvp *entity.EventRSVP) error {
	rsvp.RespondedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": rsvp.ID}, rsvp)
	return err
}

func (r *eventRSVPRepository) Delete(ctx context.Context, eventID, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{
		"event_id": eventID,
		"user_id":  userID,
	})
	return err
}

func (r *eventRSVPRepository) CountByEventIDAndStatus(ctx context.Context, eventID primitive.ObjectID, status entity.RSVPStatus) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{
		"event_id": eventID,
		"status":   status,
	})
}
