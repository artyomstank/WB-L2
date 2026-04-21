package main

import (
	"testing"
)

func TestCreateEvent(t *testing.T) {
	calendar := NewCalendar()

	event, err := calendar.CreateEvent(1, "2026-04-22", "Test Event")
	if err != nil {
		t.Fatalf("CreateEvent failed: %v", err)
	}

	if event.ID != 1 {
		t.Errorf("Expected ID 1, got %d", event.ID)
	}
	if event.UserID != 1 {
		t.Errorf("Expected UserID 1, got %d", event.UserID)
	}
	if event.Date != "2026-04-22" {
		t.Errorf("Expected Date 2026-04-22, got %s", event.Date)
	}
	if event.Title != "Test Event" {
		t.Errorf("Expected Title 'Test Event', got %s", event.Title)
	}
}

func TestCreateEventInvalidDate(t *testing.T) {
	calendar := NewCalendar()

	_, err := calendar.CreateEvent(1, "invalid-date", "Test Event")
	if err == nil {
		t.Error("Expected error for invalid date, got nil")
	}
}

func TestCreateEventEmptyTitle(t *testing.T) {
	calendar := NewCalendar()

	_, err := calendar.CreateEvent(1, "2026-04-22", "")
	if err == nil {
		t.Error("Expected error for empty title, got nil")
	}
}

func TestUpdateEvent(t *testing.T) {
	calendar := NewCalendar()

	event, _ := calendar.CreateEvent(1, "2026-04-22", "Original Event")

	updatedEvent, err := calendar.UpdateEvent(event.ID, 1, "2026-04-23", "Updated Event")
	if err != nil {
		t.Fatalf("UpdateEvent failed: %v", err)
	}

	if updatedEvent.Date != "2026-04-23" {
		t.Errorf("Expected Date 2026-04-23, got %s", updatedEvent.Date)
	}
	if updatedEvent.Title != "Updated Event" {
		t.Errorf("Expected Title 'Updated Event', got %s", updatedEvent.Title)
	}
}

func TestUpdateEventNotFound(t *testing.T) {
	calendar := NewCalendar()

	_, err := calendar.UpdateEvent(999, 1, "2026-04-22", "Test Event")
	if err == nil {
		t.Error("Expected error for non-existent event, got nil")
	}
}

func TestDeleteEvent(t *testing.T) {
	calendar := NewCalendar()

	event, _ := calendar.CreateEvent(1, "2026-04-22", "Test Event")

	err := calendar.DeleteEvent(event.ID)
	if err != nil {
		t.Fatalf("DeleteEvent failed: %v", err)
	}

	err = calendar.DeleteEvent(event.ID)
	if err == nil {
		t.Error("Expected error when deleting non-existent event, got nil")
	}
}

func TestGetEventsForDay(t *testing.T) {
	calendar := NewCalendar()

	calendar.CreateEvent(1, "2026-04-22", "Event 1")
	calendar.CreateEvent(1, "2026-04-22", "Event 2")
	calendar.CreateEvent(1, "2026-04-23", "Event 3")
	calendar.CreateEvent(2, "2026-04-22", "Event 4")

	events, err := calendar.GetEventsForDay(1, "2026-04-22")
	if err != nil {
		t.Fatalf("GetEventsForDay failed: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("Expected 2 events, got %d", len(events))
	}
}

func TestGetEventsForWeek(t *testing.T) {
	calendar := NewCalendar()

	calendar.CreateEvent(1, "2026-04-22", "Event 1")
	calendar.CreateEvent(1, "2026-04-25", "Event 2")
	calendar.CreateEvent(1, "2026-04-30", "Event 3")
	calendar.CreateEvent(1, "2026-05-01", "Event 4")

	events, err := calendar.GetEventsForWeek(1, "2026-04-22")
	if err != nil {
		t.Fatalf("GetEventsForWeek failed: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("Expected 2 events, got %d", len(events))
	}
}

func TestGetEventsForMonth(t *testing.T) {
	calendar := NewCalendar()

	calendar.CreateEvent(1, "2026-04-01", "Event 1")
	calendar.CreateEvent(1, "2026-04-15", "Event 2")
	calendar.CreateEvent(1, "2026-04-30", "Event 3")
	calendar.CreateEvent(1, "2026-05-01", "Event 4")

	events, err := calendar.GetEventsForMonth(1, "2026-04-01")
	if err != nil {
		t.Fatalf("GetEventsForMonth failed: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("Expected 3 events, got %d", len(events))
	}
}

func TestValidateDate(t *testing.T) {
	tests := []struct {
		date    string
		wantErr bool
	}{
		{"2026-04-22", false},
		{"2026-12-31", false},
		{"invalid", true},
		{"2026/04/22", true},
		{"22-04-2026", true},
		{"", true},
	}

	for _, tt := range tests {
		err := validateDate(tt.date)
		if (err != nil) != tt.wantErr {
			t.Errorf("validateDate(%q) error = %v, wantErr %v", tt.date, err, tt.wantErr)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	calendar := NewCalendar()

	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			calendar.CreateEvent(id, "2026-04-22", "Concurrent Event")
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	for i := 0; i < 10; i++ {
		go func(id int) {
			calendar.GetEventsForDay(id, "2026-04-22")
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func BenchmarkCreateEvent(b *testing.B) {
	calendar := NewCalendar()
	for i := 0; i < b.N; i++ {
		calendar.CreateEvent(1, "2026-04-22", "Benchmark Event")
	}
}

func BenchmarkGetEventsForDay(b *testing.B) {
	calendar := NewCalendar()
	for i := 0; i < 100; i++ {
		calendar.CreateEvent(1, "2026-04-22", "Event")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calendar.GetEventsForDay(1, "2026-04-22")
	}
}
