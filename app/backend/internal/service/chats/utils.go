package chats

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	DefaultHistoryCount int = 50
	MaxHistoryCount     int = 100
	MaxRoomMembers      int = 128
	// MaxMessageLength bounds a chat message, in characters (runes).
	MaxMessageLength int = 2000
	// writeMessageTimeout bounds the background write of one chat message.
	writeMessageTimeout = 10 * time.Second
)

type ResultOfWriteMessage struct {
	MessageId bson.ObjectID
	CreatedAt time.Time
}
