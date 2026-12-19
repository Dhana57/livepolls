package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	Name         string        `bson:"name" json:"name"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"passwordHash" json:"-"`
	CreatedAt    time.Time     `bson:"createdAt" json:"createdAt"`
}

type Option struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int64  `bson:"votes" json:"votes"`
}

type Poll struct {
	ID         bson.ObjectID `bson:"_id" json:"id"`
	Question   string        `bson:"question" json:"question"`
	Options    []Option      `bson:"options" json:"options"`
	CreatorID  bson.ObjectID `bson:"creatorId" json:"creatorId"`
	Active     bool          `bson:"active" json:"active"`
	TotalVotes int64         `bson:"totalVotes" json:"totalVotes"`
	CreatedAt  time.Time     `bson:"createdAt" json:"createdAt"`
}

// Vote is the durable record that one voter voted once on one poll.
type Vote struct {
	PollID    bson.ObjectID `bson:"pollId"`
	VoterKey  string        `bson:"voterKey"`
	OptionID  string        `bson:"optionId"`
	CreatedAt time.Time     `bson:"createdAt"`
}

type VoteRequest struct {
	OptionID string `json:"optionId" binding:"required"`
	VoterID  string `json:"voterId"` // anonymous browser id (logged-in users are keyed by user id)
}

// WSMessage is pushed to every WebSocket client watching a poll.
// Type: "snapshot" | "update" | "deleted".
type WSMessage struct {
	Type       string   `json:"type"`
	PollID     string   `json:"pollId"`
	Options    []Option `json:"options,omitempty"`
	TotalVotes int64    `json:"totalVotes"`
	Active     bool     `json:"active"`
}
