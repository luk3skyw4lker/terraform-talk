package main

import (
	"context"

	"cloud.google.com/go/firestore"
)

// firestoreHistory guarda as perguntas na coleção "perguntas" do Firestore.
type firestoreHistory struct {
	client *firestore.Client
}

const historyCollection = "perguntas"

func (h *firestoreHistory) Save(ctx context.Context, e Entry) error {
	_, _, err := h.client.Collection(historyCollection).Add(ctx, e)
	return err
}

func (h *firestoreHistory) List(ctx context.Context, limit int) ([]Entry, error) {
	docs, err := h.client.Collection(historyCollection).
		OrderBy("createdAt", firestore.Desc).
		Limit(limit).
		Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(docs))
	for _, d := range docs {
		var e Entry
		if err := d.DataTo(&e); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}
