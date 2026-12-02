package model

import "time"

type Cursor struct {
	CreatedAt time.Time
	ID        string
}

type ListParams struct {
	Query  string
	Author string
	Limit  int
	Cursor *Cursor
}

type ListResult struct {
	Items      []Article `json:"items"`
	NextCursor string    `json:"next_cursor,omitempty"`
}
