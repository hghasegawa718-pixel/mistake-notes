package main

import (
	"database/sql"
)

func listNotes(db *sql.DB) ([]Note, error) {
	Notes := make([]Note, 0)
	rows, err := db.Query("SELECT id,title,topic FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var n Note
		err := rows.Scan(&n.ID, &n.Title, &n.Topic)
		if err != nil {
			return nil, err
		}
		Notes = append(Notes, n)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return Notes, nil
}

func addNote(db *sql.DB, title string, topic string) (Note, error) {
	var id int
	err := db.QueryRow("INSERT INTO notes(title,topic) VALUES ($1,$2) RETURNING id", title, topic).Scan(&id)
	if err != nil {
		return Note{}, err
	}
	return Note{
		ID:    id,
		Title: title,
		Topic: topic,
	}, nil
}
