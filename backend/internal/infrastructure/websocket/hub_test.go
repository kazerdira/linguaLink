package websocket

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func newTestRedisClient(t *testing.T) (*redis.Client, *miniredis.Miniredis) {
	mr, err := miniredis.Run()
	assert.NoError(t, err)

	client, err := redis.NewClient(mr.Addr())
	assert.NoError(t, err)

	return client, mr
}

func TestHub_Register(t *testing.T) {
	redisClient, mr := newTestRedisClient(t)
	defer mr.Close()

	hub := NewHub(redisClient)
	go hub.Run()

	userID := primitive.NewObjectID()
	client := &Client{
		hub:    hub,
		UserID: userID,
		send:   make(chan *Message, 256),
	}

	hub.Register(client)

	// Wait for registration
	time.Sleep(10 * time.Millisecond)

	assert.True(t, hub.IsUserOnline(userID))
	assert.Equal(t, 1, hub.GetConnectedCount())
}

func TestHub_SendToUser_Local(t *testing.T) {
	redisClient, mr := newTestRedisClient(t)
	defer mr.Close()

	hub := NewHub(redisClient)
	go hub.Run()

	userID := primitive.NewObjectID()
	client := &Client{
		hub:    hub,
		UserID: userID,
		send:   make(chan *Message, 256),
	}

	hub.Register(client)
	time.Sleep(10 * time.Millisecond)

	// Send message
	hub.SendToUser(userID, MessageTypeMessage, "hello")

	// Verify message received on client channel
	// Verify message received on client channel
	timeout := time.After(1 * time.Second)
	for {
		select {
		case msg := <-client.send:
			if msg.Type == MessageTypePresence {
				continue
			}
			assert.Equal(t, MessageTypeMessage, msg.Type)
			assert.Equal(t, "hello", msg.Data)
			return
		case <-timeout:
			t.Fatal("timeout waiting for message")
		}
	}
}

func TestHub_SendToUser_Remote(t *testing.T) {
	redisClient, mr := newTestRedisClient(t)
	defer mr.Close()

	hub := NewHub(redisClient)
	go hub.Run()

	// Subscribe to redis manually to check if hub publishes
	ctx := context.Background()
	pubsub := redisClient.Subscribe(ctx, "server_broadcast")
	defer pubsub.Close()
	// Wait for subscription to be active
	_, err := pubsub.Receive(ctx)
	assert.NoError(t, err)

	userID := primitive.NewObjectID() // User NOT registered on this hub

	// Send message
	hub.SendToUser(userID, MessageTypeMessage, "remote hello")

	// Verify message published to Redis
	ch := pubsub.Channel()
	select {
	case msg := <-ch:
		var payload InterServerMessage
		err := json.Unmarshal([]byte(msg.Payload), &payload)
		assert.NoError(t, err)
		assert.Equal(t, userID.Hex(), payload.RecipientID)
		assert.Equal(t, MessageTypeMessage, payload.MsgType)
		assert.Equal(t, "remote hello", payload.Data)
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for redis message")
	}
}

func TestHub_ReceiveFromRedis(t *testing.T) {
	redisClient, mr := newTestRedisClient(t)
	defer mr.Close()

	hub := NewHub(redisClient)
	go hub.Run()

	userID := primitive.NewObjectID()
	client := &Client{
		hub:    hub,
		UserID: userID,
		send:   make(chan *Message, 256),
	}

	hub.Register(client)
	time.Sleep(50 * time.Millisecond) // Wait for hub to subscribe to redis

	// Publish message to Redis pretending to be another server
	payload := InterServerMessage{
		RecipientID: userID.Hex(),
		MsgType:     MessageTypeMessage,
		Data:        "from remote",
	}
	payloadBytes, _ := json.Marshal(payload)

	redisClient.Publish(context.Background(), "server_broadcast", payloadBytes)

	// Verify hub received it and forwarded to client
	// Note: We might receive a presence message first
	timeout := time.After(2 * time.Second)
	for {
		select {
		case msg := <-client.send:
			t.Logf("Received message type: %s, Data: %+v", msg.Type, msg.Data)
			if msg.Type == MessageTypePresence {
				continue
			}
			assert.Equal(t, MessageTypeMessage, msg.Type)
			assert.Equal(t, "from remote", msg.Data)
			return
		case <-timeout:
			t.Fatal("timeout waiting for message from redis")
		}
	}
}
