package users

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

var ErrProgress = errors.New("invalid progress")
var ErrConflict = errors.New("progress has changed")

func (s *Service) SyncProgress(ctx context.Context, uid int64, slot string, payload *string, revision int32) (row dbsqlc.UserProgress, err error) {
	job := ""
	limit := 256 << 10
	switch {
	case slot == "retention":
		if payload != nil && *payload != `{"days":0}` && *payload != `{"days":30}` && *payload != `{"days":90}` {
			return row, ErrProgress
		}
	case slot == "study", slot == "composer", slot == "library", slot == "highlights", slot == "exam", slot == "templates":
	case strings.HasPrefix(slot, "draft/") && len(slot) > 6 && len(slot) <= 100:
		job = slot[6:]
		limit = 1 << 20
	default:
		return row, ErrProgress
	}
	if payload == nil {
		row, err = s.q.GetProgress(ctx, dbsqlc.GetProgressParams{UserID: uid, Slot: slot})
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return
	}
	if revision < 0 || len(*payload) > limit || (*payload != "" && ((*payload)[0] != '{' || !json.Valid([]byte(*payload)))) {
		return row, ErrProgress
	}
	if revision == 0 {
		row, err = s.q.CreateProgress(ctx, dbsqlc.CreateProgressParams{UserID: uid, Slot: slot, Job: job, Payload: *payload})
	} else {
		row, err = s.q.UpdateProgress(ctx, dbsqlc.UpdateProgressParams{UserID: uid, Slot: slot, Revision: revision, Payload: *payload})
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrConflict
	}
	return
}
