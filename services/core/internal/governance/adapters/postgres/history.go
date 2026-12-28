package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// History keeps the history of changes on the transaction in ctx.
type History struct{}

var _ ports.HistoryRepository = History{}

func NewHistory() History { return History{} }

func (History) List(ctx context.Context, association uuid.UUID, after *ports.MeetingKey, limit int) ([]ports.ChangeRecord, error) {
	// limit is bounded by app.MaxPageSize, so it fits int32.
	arg := sqlcgen.ListChangesParams{AssociationID: uuidOf(association), RowLimit: pgtype.Int4{Int32: int32(limit), Valid: true}}
	if after != nil {
		arg.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		arg.AfterID = uuidOf(after.ID)
	}
	return listChanges(ctx, arg)
}

func (History) OfDocuments(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]ports.ChangeRecord, error) {
	return listChanges(ctx, sqlcgen.ListChangesParams{AssociationID: uuidOf(association), DocumentIds: uuidsOf(documents)})
}

func listChanges(ctx context.Context, arg sqlcgen.ListChangesParams) ([]ports.ChangeRecord, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListChanges(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]ports.ChangeRecord, len(rows))
	for i, r := range rows {
		c := ports.ChangeRecord{
			ID: r.ID.Bytes, At: r.CreatedAt.Time, Section: r.Section, Action: r.Action, Subject: textPtr(r.Subject),
			ByName: given(r.ChangedByName), ByEmail: given(r.ChangedByEmail), Recorded: r.Recorded,
		}
		if c.Before, err = changeValues(r.Before); err != nil {
			return nil, err
		}
		if c.After, err = changeValues(r.After); err != nil {
			return nil, err
		}
		out[i] = c
	}
	return out, nil
}

func given(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// changeValues reads a jsonb object of strings, whole numbers and true as strings.
func changeValues(raw []byte) (map[string]string, error) {
	if raw == nil {
		return nil, nil
	}
	var in map[string]any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&in); err != nil {
		return nil, errors.New("history: a stored change is not a JSON object") // the decoder's text may quote a value
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if v != nil {
			out[k] = fmt.Sprint(v)
		}
	}
	return out, nil
}

func (History) DeletedLines(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]ports.DeletedLine, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListDeletedDocumentLines(ctx, sqlcgen.ListDeletedDocumentLinesParams{AssociationID: uuidOf(association), Ids: uuidsOf(documents)})
	if err != nil {
		return nil, err
	}
	out := make([]ports.DeletedLine, len(rows))
	for i, r := range rows {
		out[i].FileName = r.OriginalName
		if out[i].Card, err = changeValues(r.Card); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (History) Insert(ctx context.Context, association uuid.UUID, r ports.ChangeRecord) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	arg := sqlcgen.InsertChangeRecordParams{
		ID: uuidOf(r.ID), AssociationID: uuidOf(association), Section: r.Section, Action: r.Action,
		Subject: textOf(r.Subject), ChangedByName: textOf(r.ByName), ChangedByEmail: textOf(r.ByEmail),
		CreatedAt: pgtype.Timestamptz{Time: r.At, Valid: !r.At.IsZero()},
	}
	for _, side := range []struct {
		values map[string]string
		column *[]byte
	}{{r.Before, &arg.Before}, {r.After, &arg.After}} {
		if len(side.values) == 0 {
			continue
		}
		if *side.column, err = json.Marshal(side.values); err != nil {
			return err
		}
	}
	return q.InsertChangeRecord(ctx, arg)
}

func (History) Actor(ctx context.Context, association uuid.UUID, date time.Time) (string, string, error) {
	q, err := queries(ctx)
	if err != nil {
		return "", "", err
	}
	email, err := q.ActorEmail(ctx)
	if err != nil || email == "" {
		return "", "", err
	}
	name, err := q.ChangeActorName(ctx, sqlcgen.ChangeActorNameParams{AssociationID: uuidOf(association), Email: email, OnDate: dateOf(date)})
	return name, email, err
}

func (History) DocumentName(ctx context.Context, association, document uuid.UUID) (string, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return "", false, err
	}
	name, err := q.ChangeDocumentName(ctx, sqlcgen.ChangeDocumentNameParams{AssociationID: uuidOf(association), ID: uuidOf(document)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return name, err == nil, err
}

func (History) Purge(ctx context.Context, association uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.PurgeChangeRecords(ctx, uuidOf(association))
}
