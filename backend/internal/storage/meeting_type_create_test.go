package storage_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func meetingTypeForCreate(id string) domain.MeetingType {
	return domain.MeetingType{
		ID:              id,
		Name:            "Знакомство",
		Description:     "Короткий звонок",
		DurationMinutes: 30,
		CreatedAt:       time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC),
	}
}

func TestMeetingTypeStoreCreateAndDuplicate(t *testing.T) {
	_, store := openCatalog(t)
	item := meetingTypeForCreate("intro")

	if err := store.CreateMeetingType(context.Background(), item); err != nil {
		t.Fatalf("create meeting type: %v", err)
	}
	if err := store.CreateMeetingType(context.Background(), item); !errors.Is(err, domain.ErrMeetingTypeExists) {
		t.Fatalf("duplicate error = %v, want ErrMeetingTypeExists", err)
	}
	items, err := store.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("list created meeting types: %v", err)
	}
	if len(items) != 1 || items[0].ID != item.ID || items[0].Name != item.Name || items[0].Description != item.Description || items[0].DurationMinutes != item.DurationMinutes || !items[0].CreatedAt.Equal(item.CreatedAt) {
		t.Errorf("stored items = %#v, want exactly %#v", items, item)
	}
}

func TestMeetingTypeStoreDoesNotClassifyCheckViolationAsConflict(t *testing.T) {
	_, store := openCatalog(t)
	item := meetingTypeForCreate("invalid-duration")
	item.DurationMinutes = 16

	err := store.CreateMeetingType(context.Background(), item)
	if err == nil {
		t.Fatal("create with invalid duration unexpectedly succeeded")
	}
	if errors.Is(err, domain.ErrMeetingTypeExists) {
		t.Errorf("CHECK violation = %v, must not be ErrMeetingTypeExists", err)
	}
}

func TestMeetingTypeStoreConcurrentDuplicateID(t *testing.T) {
	_, store := openCatalog(t)
	const attempts = 8
	start := make(chan struct{})
	results := make(chan error, attempts)
	for range attempts {
		go func() {
			<-start
			results <- store.CreateMeetingType(context.Background(), meetingTypeForCreate("intro"))
		}()
	}
	close(start)

	created := 0
	conflicts := 0
	for range attempts {
		select {
		case err := <-results:
			switch {
			case err == nil:
				created++
			case errors.Is(err, domain.ErrMeetingTypeExists):
				conflicts++
			default:
				t.Errorf("unexpected concurrent create error: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("concurrent creates did not finish")
		}
	}
	if created != 1 || conflicts != attempts-1 {
		t.Errorf("created = %d, conflicts = %d, want 1 and %d", created, conflicts, attempts-1)
	}
	items, err := store.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("list after concurrent creates: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("stored item count = %d, want 1", len(items))
	}
}

func TestMeetingTypeSchemaRejectsNullRequiredFieldsAndInvalidDurations(t *testing.T) {
	db, _ := openCatalog(t)
	queries := []string{
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES (NULL, 'Name', '', 30, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('null-name', NULL, '', 30, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('null-description', 'Name', NULL, 30, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('null-duration', 'Name', '', NULL, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('null-created', 'Name', '', 30, NULL)`,
	}
	for _, duration := range []int{0, 14, 16, 481, 495} {
		queries = append(queries, fmt.Sprintf(`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('duration-%d', 'Name', '', %d, '2026-01-01T10:00:00Z')`, duration, duration))
	}
	for _, query := range queries {
		if _, err := db.Exec(query); err == nil {
			t.Errorf("query unexpectedly succeeded: %s", query)
		}
	}
}

func TestCatalogOrdersWithinASecondWithoutLosingPrecision(t *testing.T) {
	_, store := openCatalog(t)
	ctx := context.Background()
	base := meetingTypeForCreate("z-base")
	next := meetingTypeForCreate("a-next")
	next.CreatedAt = base.CreatedAt.Add(time.Nanosecond).In(time.FixedZone("owner", 3*3600))
	for _, item := range []domain.MeetingType{next, base} {
		if err := store.CreateMeetingType(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	items, err := store.ListMeetingTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != base.ID || items[1].ID != next.ID || !items[1].CreatedAt.Equal(next.CreatedAt) {
		t.Fatalf("catalog = %+v, want base then next with its nanosecond intact", items)
	}
}
