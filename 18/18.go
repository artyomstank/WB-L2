package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Event struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Date   string `json:"date"`
	Title  string `json:"title"`
}

type Calendar struct {
	events map[int]Event
	nextID int
	mu     sync.RWMutex
}

func NewCalendar() *Calendar {
	return &Calendar{
		events: make(map[int]Event),
		nextID: 1,
	}
}

func (c *Calendar) CreateEvent(userID int, date, title string) (Event, error) {
	if err := validateDate(date); err != nil {
		return Event{}, err
	}
	if title == "" {
		return Event{}, fmt.Errorf("title cannot be empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	event := Event{
		ID:     c.nextID,
		UserID: userID,
		Date:   date,
		Title:  title,
	}
	c.events[c.nextID] = event
	c.nextID++

	return event, nil
}

func (c *Calendar) UpdateEvent(id, userID int, date, title string) (Event, error) {
	if err := validateDate(date); err != nil {
		return Event{}, err
	}
	if title == "" {
		return Event{}, fmt.Errorf("title cannot be empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	event, exists := c.events[id]
	if !exists {
		return Event{}, fmt.Errorf("event not found")
	}

	event.UserID = userID
	event.Date = date
	event.Title = title
	c.events[id] = event

	return event, nil
}

func (c *Calendar) DeleteEvent(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.events[id]; !exists {
		return fmt.Errorf("event not found")
	}

	delete(c.events, id)
	return nil
}

func (c *Calendar) GetEventsForDay(userID int, date string) ([]Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []Event
	for _, event := range c.events {
		if event.UserID == userID && event.Date == date {
			result = append(result, event)
		}
	}

	return result, nil
}

func (c *Calendar) GetEventsForWeek(userID int, date string) ([]Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}

	startDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, err
	}
	endDate := startDate.AddDate(0, 0, 7)

	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []Event
	for _, event := range c.events {
		if event.UserID != userID {
			continue
		}

		eventDate, err := time.Parse("2006-01-02", event.Date)
		if err != nil {
			continue
		}

		if (eventDate.Equal(startDate) || eventDate.After(startDate)) && eventDate.Before(endDate) {
			result = append(result, event)
		}
	}

	return result, nil
}

func (c *Calendar) GetEventsForMonth(userID int, date string) ([]Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}

	startDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, err
	}
	endDate := startDate.AddDate(0, 1, 0)

	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []Event
	for _, event := range c.events {
		if event.UserID != userID {
			continue
		}

		eventDate, err := time.Parse("2006-01-02", event.Date)
		if err != nil {
			continue
		}

		if (eventDate.Equal(startDate) || eventDate.After(startDate)) && eventDate.Before(endDate) {
			result = append(result, event)
		}
	}

	return result, nil
}

func validateDate(date string) error {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}
	return nil
}

type Server struct {
	calendar *Calendar
	logger   *log.Logger
}

func NewServer(calendar *Calendar, logger *log.Logger) *Server {
	return &Server{
		calendar: calendar,
		logger:   logger,
	}
}

func (s *Server) loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		s.logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		next(w, r)
	}
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

func sendResult(w http.ResponseWriter, data interface{}) {
	sendJSON(w, http.StatusOK, map[string]interface{}{"result": data})
}

func (s *Server) handleCreateEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		UserID int    `json:"user_id"`
		Date   string `json:"date"`
		Title  string `json:"title"`
	}

	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			sendError(w, http.StatusBadRequest, "invalid form data")
			return
		}
		fmt.Sscanf(r.FormValue("user_id"), "%d", &req.UserID)
		req.Date = r.FormValue("date")
		req.Title = r.FormValue("title")
	}

	event, err := s.calendar.CreateEvent(req.UserID, req.Date, req.Title)
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	sendResult(w, event)
}

func (s *Server) handleUpdateEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		ID     int    `json:"id"`
		UserID int    `json:"user_id"`
		Date   string `json:"date"`
		Title  string `json:"title"`
	}

	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			sendError(w, http.StatusBadRequest, "invalid form data")
			return
		}
		fmt.Sscanf(r.FormValue("id"), "%d", &req.ID)
		fmt.Sscanf(r.FormValue("user_id"), "%d", &req.UserID)
		req.Date = r.FormValue("date")
		req.Title = r.FormValue("title")
	}

	event, err := s.calendar.UpdateEvent(req.ID, req.UserID, req.Date, req.Title)
	if err != nil {
		if err.Error() == "event not found" {
			sendError(w, http.StatusServiceUnavailable, err.Error())
		} else {
			sendError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	sendResult(w, event)
}

func (s *Server) handleDeleteEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			sendError(w, http.StatusBadRequest, "invalid form data")
			return
		}
		fmt.Sscanf(r.FormValue("id"), "%d", &req.ID)
	}

	if err := s.calendar.DeleteEvent(req.ID); err != nil {
		sendError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	sendResult(w, "event deleted")
}

func (s *Server) handleEventsForDay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var userID int
	fmt.Sscanf(r.URL.Query().Get("user_id"), "%d", &userID)
	date := r.URL.Query().Get("date")

	events, err := s.calendar.GetEventsForDay(userID, date)
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	sendResult(w, events)
}

func (s *Server) handleEventsForWeek(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var userID int
	fmt.Sscanf(r.URL.Query().Get("user_id"), "%d", &userID)
	date := r.URL.Query().Get("date")

	events, err := s.calendar.GetEventsForWeek(userID, date)
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	sendResult(w, events)
}

func (s *Server) handleEventsForMonth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var userID int
	fmt.Sscanf(r.URL.Query().Get("user_id"), "%d", &userID)
	date := r.URL.Query().Get("date")

	events, err := s.calendar.GetEventsForMonth(userID, date)
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	sendResult(w, events)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger := log.New(os.Stdout, "[CALENDAR] ", log.LstdFlags)
	calendar := NewCalendar()
	server := NewServer(calendar, logger)

	http.HandleFunc("/create_event", server.loggingMiddleware(server.handleCreateEvent))
	http.HandleFunc("/update_event", server.loggingMiddleware(server.handleUpdateEvent))
	http.HandleFunc("/delete_event", server.loggingMiddleware(server.handleDeleteEvent))
	http.HandleFunc("/events_for_day", server.loggingMiddleware(server.handleEventsForDay))
	http.HandleFunc("/events_for_week", server.loggingMiddleware(server.handleEventsForWeek))
	http.HandleFunc("/events_for_month", server.loggingMiddleware(server.handleEventsForMonth))

	logger.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logger.Fatalf("Server failed: %v", err)
	}
}
