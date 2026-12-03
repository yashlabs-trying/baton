package controlplane

import (
	"strings"
	"testing"
)

func TestSessionsDefaultNeedsNoStorePath(t *testing.T) {
	c := Default()
	c.Model.ID = "qwen2.5-0.5b-instruct"
	c.Backend.BaseURL = "http://127.0.0.1:8000"
	if !c.Sessions.Enabled || c.Sessions.JournalPath != "" {
		t.Fatalf("default sessions = %+v", c.Sessions)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
}

func TestSQLitePathRejectedWithMigrationMessage(t *testing.T) {
	c := Default()
	c.Model.ID = "qwen2.5-0.5b-instruct"
	c.Backend.BaseURL = "http://127.0.0.1:8000"
	c.Sessions.SQLitePath = "baton.db"
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "journal_path") {
		t.Fatalf("err = %v", err)
	}
}
