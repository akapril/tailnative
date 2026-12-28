package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/akapril/tailnative/examples/05-triage/internal/localfile"
)

const boardVersion = 1

func openBoard(path string) (Board, func(Board) error, error) {
	file, data, err := localfile.Read(path)
	if err != nil {
		return Board{}, nil, err
	}
	board := Board{NextID: 1, Items: []Item{}}
	if data != nil {
		board, err = decodeBoard(data)
		if err != nil {
			return Board{}, nil, fmt.Errorf("invalid board %q: %w", path, err)
		}
	}
	save := func(next Board) error {
		if next.Items == nil {
			next.Items = []Item{}
		}
		if err := validateBoard(next); err != nil {
			return err
		}
		data, err := json.MarshalIndent(struct {
			Version int `json:"version"`
			Board
		}{boardVersion, next}, "", "  ")
		if err != nil {
			return err
		}
		return file.Save(append(data, '\n'))
	}
	return board, save, nil
}

func decodeBoard(data []byte) (Board, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return Board{}, fmt.Errorf("empty file")
	}
	if !utf8.Valid(data) {
		return Board{}, fmt.Errorf("invalid UTF-8")
	}
	var version int
	var board Board
	var items []json.RawMessage
	if err := decodeFields(data, map[string]any{
		"version": &version, "nextId": &board.NextID, "items": &items,
	}); err != nil {
		return Board{}, err
	}
	if version != boardVersion {
		return Board{}, fmt.Errorf("unsupported board version %d", version)
	}
	board.Items = make([]Item, len(items))
	for i, raw := range items {
		item := &board.Items[i]
		if err := decodeFields(raw, map[string]any{
			"id": &item.ID, "title": &item.Title, "notes": &item.Notes,
			"status": &item.Status, "priority": &item.Priority,
		}); err != nil {
			return Board{}, fmt.Errorf("items[%d]: %w", i, err)
		}
	}
	return board, validateBoard(board)
}

// A future save rewrites the complete object. Reject duplicate, missing and
// unrecognized keys instead of silently discarding part of the user's data.
func decodeFields(data []byte, fields map[string]any, optional ...string) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return fmt.Errorf("expected a JSON object")
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := tok.(string)
		if !ok || fields[key] == nil {
			return fmt.Errorf("unknown or duplicate field %q", tok)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		if bytes.Equal(raw, []byte("null")) {
			return fmt.Errorf("null field %q", key)
		}
		if err := json.Unmarshal(raw, fields[key]); err != nil {
			return fmt.Errorf("field %q: %w", key, err)
		}
		delete(fields, key)
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing data")
	}
	for _, name := range optional {
		delete(fields, name)
	}
	for missing := range fields {
		return fmt.Errorf("missing field %q", missing)
	}
	return nil
}
