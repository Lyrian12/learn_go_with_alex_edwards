package mocks

import (
	"context"
	"gojourney/internal/models"
	"time"
)

var mockSnippet = &models.Snippet{
	ID:      1,
	Title:   "An old silent pond",
	Content: "An old silent pond...\nA frog jumps into the pond,\nsplash! Silence again.",
	Created: time.Now(),
	Expires: time.Now().Add(7 * 24 * time.Hour),
}

type SnippetModel struct{}

func (m *SnippetModel) Insert(ctx context.Context, title, content string, expires int) (int, error) {
	return 2, nil
}
func (m *SnippetModel) Get(ctx context.Context, id int) (*models.Snippet, error) {
	switch id {
	case 1:
		return mockSnippet, nil
	default:
		return nil, models.ErrNoRecord
	}
}
func (m *SnippetModel) Latest(ctx context.Context) ([]*models.Snippet, error) {
	return []*models.Snippet{mockSnippet}, nil
}
