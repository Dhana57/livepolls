package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"live-polling-tool/internal/config"
	"live-polling-tool/internal/models"
	"live-polling-tool/internal/realtime"
)

type VoteHandler struct {
	App *config.App
	Hub *realtime.Hub
}

// voterKeyFor identifies a voter: user id if logged in, otherwise the anonymous browser id, otherwise IP.
func voterKeyFor(c *gin.Context, anonID string) string {
	if uid := c.GetString("userID"); uid != "" {
		return "u:" + uid
	}
	if n := len(anonID); n >= 8 && n <= 64 {
		return "a:" + anonID
	}
	return "ip:" + c.ClientIP()
}

// CastVote: dedupe (Redis SADD, atomic) -> durable record (Mongo unique index)
// -> atomic counter (Redis HINCRBY) -> sync Mongo totals -> publish to Redis Pub/Sub.
func (h *VoteHandler) CastVote(c *gin.Context) {
	oid, ok := parsePollID(c)
	if !ok {
		return
	}
	var req models.VoteRequest
	if c.ShouldBindJSON(&req) != nil {
		fail(c, http.StatusBadRequest, "choose an option to vote")
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()

	var p models.Poll
	if err := h.App.Polls().FindOne(ctx, bson.M{"_id": oid}).Decode(&p); err != nil {
		fail(c, http.StatusNotFound, "poll not found")
		return
	}
	if !p.Active {
		fail(c, http.StatusForbidden, "this poll is closed")
		return
	}
	valid := false
	for _, o := range p.Options {
		if o.ID == req.OptionID {
			valid = true
		}
	}
	if !valid {
		fail(c, http.StatusBadRequest, "unknown option")
		return
	}

	id := oid.Hex()
	applyCounts(ctx, h.App, &p) // make sure counters exist before incrementing
	key := voterKeyFor(c, req.VoterID)

	added, err := h.App.Redis.SAdd(ctx, votersKey(id), key).Result()
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "voting is temporarily unavailable")
		return
	}
	if added == 0 {
		fail(c, http.StatusConflict, "you have already voted on this poll")
		return
	}
	_, err = h.App.Votes().InsertOne(ctx, models.Vote{PollID: oid, VoterKey: key, OptionID: req.OptionID, CreatedAt: time.Now().UTC()})
	if err != nil {
		h.App.Redis.SRem(ctx, votersKey(id), key)
		if mongo.IsDuplicateKeyError(err) {
			h.App.Redis.SAdd(ctx, votersKey(id), key) // Redis lost the set; restore it
			fail(c, http.StatusConflict, "you have already voted on this poll")
			return
		}
		fail(c, http.StatusInternalServerError, "could not record vote")
		return
	}

	if err := h.App.Redis.HIncrBy(ctx, votesKey(id), req.OptionID, 1).Err(); err != nil {
		log.Printf("hincrby: %v", err)
	}
	if _, err := h.App.Polls().UpdateOne(ctx,
		bson.M{"_id": oid, "options.id": req.OptionID},
		bson.M{"$inc": bson.M{"options.$.votes": 1, "totalVotes": 1}}); err != nil {
		log.Printf("mongo sync: %v", err)
	}

	applyCounts(ctx, h.App, &p)
	publish(ctx, h.App, p, "update")
	c.JSON(http.StatusOK, gin.H{"poll": p, "myVote": req.OptionID})
}

// Stream upgrades to a WebSocket and pushes live results for one poll.
func (h *VoteHandler) Stream(c *gin.Context) {
	oid, ok := parsePollID(c)
	if !ok {
		return
	}
	ctx, cancel := dbCtx(c)
	var p models.Poll
	err := h.App.Polls().FindOne(ctx, bson.M{"_id": oid}).Decode(&p)
	if err == nil {
		applyCounts(ctx, h.App, &p)
	}
	cancel()
	if err != nil {
		fail(c, http.StatusNotFound, "poll not found")
		return
	}
	snapshot, _ := jsonBytes(buildMessage(p, "snapshot"))
	h.Hub.Serve(c.Writer, c.Request, oid.Hex(), snapshot)
}
