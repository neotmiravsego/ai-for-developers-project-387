// Command server starts the Calendar HTTP backend.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/httpapi"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func run() error {
	schedule, err := domain.LoadSchedule(os.LookupEnv)
	if err != nil {
		return fmt.Errorf("load schedule configuration: %w", err)
	}

	path, err := databasePath()
	if err != nil {
		return err
	}
	var static *os.Root
	if dir, enabled := os.LookupEnv("STATIC_DIR"); enabled {
		static, err = os.OpenRoot(dir)
		if err != nil {
			return fmt.Errorf("open STATIC_DIR: %w", err)
		}
		defer func() {
			if err := static.Close(); err != nil {
				log.Printf("close STATIC_DIR: %v", err)
			}
		}()
		if info, err := static.Stat("index.html"); err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("STATIC_DIR must contain index.html")
		}
		index, err := static.Open("index.html")
		if err != nil {
			return fmt.Errorf("open STATIC_DIR/index.html for reading: %w", err)
		}
		if err := index.Close(); err != nil {
			return fmt.Errorf("close STATIC_DIR/index.html: %w", err)
		}
	}
	db, err := storage.OpenSQLite(path)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	handler := httpapi.NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db), schedule, time.Now, static)
	addr := ":" + port()
	log.Printf("backend listening on http://localhost%s", addr)
	return http.ListenAndServe(addr, handler)
}

func port() string {
	if value := os.Getenv("PORT"); value != "" {
		return value
	}
	return "8080"
}

func databasePath() (string, error) {
	value, present := os.LookupEnv("DB_PATH")
	if !present {
		return "data/calendar.db", nil
	}
	if value == "" {
		return "", fmt.Errorf("DB_PATH must not be empty")
	}
	return value, nil
}
