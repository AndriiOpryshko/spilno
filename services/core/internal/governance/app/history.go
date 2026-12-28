package app

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// HistoryService keeps and lists who changed what; every call runs on the transaction in ctx.
// No error or log of it carries a value: values hold personal data.
type HistoryService struct {
	repo ports.HistoryRepository
	now  func() time.Time
}

func NewHistoryService(repo ports.HistoryRepository) *HistoryService {
	return &HistoryService{repo: repo, now: time.Now}
}

// Change is one entry of the history as it is shown.
type Change struct {
	ports.ChangeRecord
	Changes []ChangeValue // in the order of domain.ChangeFields
}

// ChangeValue is the old and the new value of one field; nil is «not given».
type ChangeValue struct {
	Field    string
	Old, New *string
}

// ChangePage is one slice of the newest-first history.
type ChangePage struct {
	Items      []Change
	NextCursor string // empty on the last page
}

// List returns up to limit entries after cursor; a cursor this service never issued is ErrInvalidCursor.
func (s *HistoryService) List(ctx context.Context, association uuid.UUID, limit int, cursor string) (ChangePage, error) {
	switch {
	case limit <= 0:
		limit = DefaultPageSize
	case limit > MaxPageSize:
		limit = MaxPageSize
	}
	var after *ports.MeetingKey
	if cursor != "" {
		key, err := decodeCursor(cursor)
		if err != nil {
			return ChangePage{}, err
		}
		after = &key
	}
	// One extra row tells whether another page follows.
	rows, err := s.repo.List(ctx, association, after, limit+1)
	if err != nil {
		return ChangePage{}, err
	}
	var page ChangePage
	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = encodeCursor(ports.MeetingKey{CreatedAt: rows[limit-1].At, ID: rows[limit-1].ID})
	}
	page.Items = make([]Change, len(rows))
	for i, r := range rows {
		page.Items[i] = Change{ChangeRecord: r, Changes: changesOf(r)}
	}
	return page, nil
}

func changesOf(r ports.ChangeRecord) []ChangeValue {
	out := []ChangeValue{}
	// A version uploaded under the name of the one before keeps the pair: it tells it from a first upload.
	upload := r.Section == domain.SectionDocument && r.Action == domain.ActionCreated
	for _, field := range domain.ChangeFields {
		old, hadOld := r.Before[field]
		now, hasNow := r.After[field]
		// An absent key and an empty string are both «not given».
		equalShown := r.Recorded || upload && field == "file_name"
		if old == "" && now == "" || old == now && !equalShown {
			continue
		}
		v := ChangeValue{Field: field}
		if hadOld && old != "" {
			v.Old = &old
		}
		if hasNow && now != "" {
			v.New = &now
		}
		out = append(out, v)
	}
	return out
}

// documentValue is a value that names a library document: compared by id, stored as its file name.
type documentValue uuid.UUID

// comparable turns a value of Record into a string or a documentValue; nil is «not given».
func comparable(v any) (any, error) {
	switch v := v.(type) {
	case nil:
		return nil, nil
	case string:
		if v == "" {
			return nil, nil
		}
		return v, nil
	case *string:
		if v == nil {
			return nil, nil
		}
		return comparable(*v)
	case int64:
		return strconv.FormatInt(v, 10), nil
	case *int64:
		if v == nil {
			return nil, nil
		}
		return comparable(*v)
	case bool:
		if !v {
			return nil, nil
		}
		return "true", nil
	case time.Time:
		if v.IsZero() {
			return nil, nil
		}
		return v.Format(dateLayout), nil
	case *time.Time:
		if v == nil {
			return nil, nil
		}
		return comparable(*v)
	case uuid.UUID:
		return comparable([16]byte(v))
	case *uuid.UUID:
		if v == nil {
			return nil, nil
		}
		return comparable(*v)
	case [16]byte:
		if v == [16]byte{} {
			return nil, nil
		}
		return documentValue(v), nil
	case *[16]byte:
		if v == nil {
			return nil, nil
		}
		return comparable(*v)
	}
	return nil, fmt.Errorf("history: a value of type %T cannot be recorded", v)
}

// Record stores what changed between before and after, under the signed-in person; keys whose values are equal
// are dropped, and nothing is written when none is left. Keys are domain.ChangeFields. Records older than 3 years
// go at the same time.
func (s *HistoryService) Record(ctx context.Context, association uuid.UUID, section, action, subject string, before, after map[string]any) error {
	keys := map[string]any{}
	maps.Copy(keys, before)
	maps.Copy(keys, after)
	r := ports.ChangeRecord{Section: section, Action: action, Before: map[string]string{}, After: map[string]string{}}
	for key := range keys {
		old, err := comparable(before[key])
		if err != nil {
			return fmt.Errorf("%w (field %s)", err, key)
		}
		now, err := comparable(after[key])
		if err != nil {
			return fmt.Errorf("%w (field %s)", err, key)
		}
		if old == now {
			continue
		}
		for _, side := range []struct {
			value any
			into  map[string]string
		}{{old, r.Before}, {now, r.After}} {
			switch v := side.value.(type) {
			case string:
				side.into[key] = v
			case documentValue:
				name, ok, err := s.repo.DocumentName(ctx, association, uuid.UUID(v))
				if err != nil {
					return err
				}
				if !ok {
					name = uuid.UUID(v).String() // still a change to show
				}
				side.into[key] = name
			}
		}
	}
	if len(r.Before) == 0 && len(r.After) == 0 {
		return nil
	}
	if subject != "" {
		r.Subject = &subject
	}
	if err := s.byActor(ctx, association, &r); err != nil {
		return err
	}
	r.ID = newID()
	if err := s.repo.Insert(ctx, association, r); err != nil {
		return err
	}
	return s.repo.Purge(ctx, association)
}

func (s *HistoryService) byActor(ctx context.Context, association uuid.UUID, r *ports.ChangeRecord) error {
	name, email, err := s.repo.Actor(ctx, association, kyivday.Today(s.now()))
	if name != "" {
		r.ByName = &name
	}
	if email != "" {
		r.ByEmail = &email
	}
	return err
}

// Purge deletes the association's records older than 3 years.
func (s *HistoryService) Purge(ctx context.Context, association uuid.UUID) error {
	return s.repo.Purge(ctx, association)
}

// Forget is the step every deletion of documents takes: what was read from their rows is stored as it was, with
// its time and author, and each document gets a «deleted» entry. splitInto names the files a split made of them.
func (s *HistoryService) Forget(association uuid.UUID, splitInto ...string) ports.Forget {
	return func(ctx context.Context, documents []uuid.UUID) error {
		if len(documents) == 0 {
			return nil
		}
		rows, err := s.repo.OfDocuments(ctx, association, documents)
		if err != nil {
			return err
		}
		for _, r := range rows {
			// Only the changed fields: a recorded row is shown whole.
			maps.DeleteFunc(r.Before, func(k, v string) bool {
				now, ok := r.After[k]
				if ok && now == v && k != "file_name" { // only an upload names its file, see changesOf
					delete(r.After, k)
					return true
				}
				return false
			})
			if err := s.repo.Insert(ctx, association, r); err != nil {
				return err
			}
		}
		lines, err := s.repo.DeletedLines(ctx, association, documents)
		if err != nil {
			return err
		}
		var actor ports.ChangeRecord
		if err := s.byActor(ctx, association, &actor); err != nil {
			return err
		}
		for _, line := range lines {
			before := map[string]string{"file_name": line.FileName}
			maps.Copy(before, line.Card)
			r := ports.ChangeRecord{
				ID: newID(), Section: domain.SectionDocument, Action: domain.ActionDeleted, Subject: &line.FileName,
				ByName: actor.ByName, ByEmail: actor.ByEmail, Before: before,
			}
			if len(splitInto) > 0 {
				r.After = map[string]string{"split_into": strings.Join(splitInto, "; ")}
			}
			if err := s.repo.Insert(ctx, association, r); err != nil {
				return err
			}
		}
		return s.repo.Purge(ctx, association)
	}
}
