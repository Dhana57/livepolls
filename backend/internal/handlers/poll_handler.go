package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"live-polling-tool/internal/config"
	"live-polling-tool/internal/models"
	"live-polling-tool/internal/realtime"
)

type PollHandler struct{ App *config.App }

// ---- Redis key helpers (see README for the data model) ----

func votesKey(pollID string) string  { return "poll:" + pollID + ":votes" }  // hash optionId -> count
func votersKey(pollID string) string { return "poll:" + pollID + ":voters" } // set of voter keys

// applyCounts overlays live Redis counters on a poll loaded from Mongo.
// If Redis has no counters yet (cold start / eviction) they are seeded from Mongo.
func applyCounts(ctx context.Context, app *config.App, p *models.Poll) {
	key := votesKey(p.ID.Hex())
	m, err := app.Redis.HGetAll(ctx, key).Result()
	if err != nil {
		return // Redis down: Mongo numbers are still a valid fallback
	}
	if len(m) == 0 {
		pipe := app.Redis.Pipeline()
		for _, o := range p.Options {
			pipe.HSetNX(ctx, key, o.ID, o.Votes)
		}
		_, _ = pipe.Exec(ctx)
		return
	}
	var total int64
	for i := range p.Options {
		n, _ := strconv.ParseInt(m[p.Options[i].ID], 10, 64)
		p.Options[i].Votes = n
		total += n
	}
	p.TotalVotes = total
}

func buildMessage(p models.Poll, typ string) models.WSMessage {
	return models.WSMessage{Type: typ, PollID: p.ID.Hex(), Options: p.Options, TotalVotes: p.TotalVotes, Active: p.Active}
}

func publish(ctx context.Context, app *config.App, p models.Poll, typ string) {
	b, _ := json.Marshal(buildMessage(p, typ))
	if err := app.Redis.Publish(ctx, realtime.ChannelPrefix+p.ID.Hex(), b).Err(); err != nil {
		log.Printf("publish: %v", err)
	}
}

func parsePollID(c *gin.Context) (bson.ObjectID, bool) {
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid poll id")
		return oid, false
	}
	return oid, true
}

func (h *PollHandler) loadOwned(c *gin.Context) (models.Poll, bool) {
	var p models.Poll
	oid, ok := parsePollID(c)
	if !ok {
		return p, false
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	if err := h.App.Polls().FindOne(ctx, bson.M{"_id": oid}).Decode(&p); err != nil {
		fail(c, http.StatusNotFound, "poll not found")
		return p, false
	}
	if p.CreatorID.Hex() != c.GetString("userID") {
		fail(c, http.StatusForbidden, "only the poll creator can do this")
		return p, false
	}
	return p, true
}

func (h *PollHandler) CreatePoll(c *gin.Context) {
	var req struct {
		Question string   `json:"question"`
		Options  []string `json:"options"`
	}
	if c.ShouldBindJSON(&req) != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if req.Question == "" || len(req.Question) > 200 {
		fail(c, http.StatusBadRequest, "question is required (max 200 characters)")
		return
	}
	var opts []models.Option
	for _, t := range req.Options {
		if t = strings.TrimSpace(t); t != "" {
			if len(t) > 100 {
				fail(c, http.StatusBadRequest, "options can be at most 100 characters")
				return
			}
			opts = append(opts, models.Option{ID: fmt.Sprintf("o%d", len(opts)+1), Text: t})
		}
	}
	if len(opts) < 2 || len(opts) > 10 {
		fail(c, http.StatusBadRequest, "a poll needs between 2 and 10 options")
		return
	}
	creator, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		fail(c, http.StatusUnauthorized, "invalid session")
		return
	}
	p := models.Poll{ID: bson.NewObjectID(), Question: req.Question, Options: opts, CreatorID: creator, Active: true, CreatedAt: time.Now().UTC()}
	ctx, cancel := dbCtx(c)
	defer cancel()
	if _, err := h.App.Polls().InsertOne(ctx, p); err != nil {
		fail(c, http.StatusInternalServerError, "could not create poll")
		return
	}
	applyCounts(ctx, h.App, &p) // seeds zeroed counters in Redis
	c.JSON(http.StatusCreated, gin.H{"poll": p})
}

func (h *PollHandler) GetMyPolls(c *gin.Context) {
	creator, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		fail(c, http.StatusUnauthorized, "invalid session")
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	cur, err := h.App.Polls().Find(ctx, bson.M{"creatorId": creator}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		fail(c, http.StatusInternalServerError, "could not load polls")
		return
	}
	polls := []models.Poll{}
	if err := cur.All(ctx, &polls); err != nil {
		fail(c, http.StatusInternalServerError, "could not load polls")
		return
	}
	for i := range polls {
		applyCounts(ctx, h.App, &polls[i])
	}
	c.JSON(http.StatusOK, gin.H{"polls": polls})
}

// GetPollByID is public. ?voterId=<anon id> lets the page know if this browser already voted.
func (h *PollHandler) GetPollByID(c *gin.Context) {
	oid, ok := parsePollID(c)
	if !ok {
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	var p models.Poll
	if err := h.App.Polls().FindOne(ctx, bson.M{"_id": oid}).Decode(&p); err != nil {
		fail(c, http.StatusNotFound, "poll not found")
		return
	}
	applyCounts(ctx, h.App, &p)

	myVote := ""
	var v models.Vote
	err := h.App.Votes().FindOne(ctx, bson.M{"pollId": oid, "voterKey": voterKeyFor(c, c.Query("voterId"))}).Decode(&v)
	if err == nil {
		myVote = v.OptionID
	} else if err != mongo.ErrNoDocuments {
		log.Printf("vote lookup: %v", err)
	}
	c.JSON(http.StatusOK, gin.H{"poll": p, "isOwner": p.CreatorID.Hex() == c.GetString("userID"), "myVote": myVote})
}

func (h *PollHandler) TogglePollStatus(c *gin.Context) {
	p, ok := h.loadOwned(c)
	if !ok {
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	p.Active = !p.Active
	if _, err := h.App.Polls().UpdateOne(ctx, bson.M{"_id": p.ID}, bson.M{"$set": bson.M{"active": p.Active}}); err != nil {
		fail(c, http.StatusInternalServerError, "could not update poll")
		return
	}
	applyCounts(ctx, h.App, &p)
	publish(ctx, h.App, p, "update")
	c.JSON(http.StatusOK, gin.H{"poll": p})
}

func (h *PollHandler) DeletePoll(c *gin.Context) {
	p, ok := h.loadOwned(c)
	if !ok {
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	if _, err := h.App.Polls().DeleteOne(ctx, bson.M{"_id": p.ID}); err != nil {
		fail(c, http.StatusInternalServerError, "could not delete poll")
		return
	}
	_, _ = h.App.Votes().DeleteMany(ctx, bson.M{"pollId": p.ID})
	h.App.Redis.Del(ctx, votesKey(p.ID.Hex()), votersKey(p.ID.Hex()))
	publish(ctx, h.App, p, "deleted")
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func jsonBytes(v any) ([]byte, error) { return json.Marshal(v) }
