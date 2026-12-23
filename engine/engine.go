package engine

import (
	"fmt"
	"os"

	"kvstore/store"
	"kvstore/wal"
)

type Engine struct {
	store *store.Store
	wal   *wal.WAL
}

func Load(path string) (*Engine, error) {
	entries, err := wal.Replay(path)
	if err != nil && !os.IsNotExist(err)  {
		return nil, fmt.Errorf("failed to replay WAL: %w", err)
	}

	s := store.NewStore()

	for _, entry := range entries {
		switch entry.Op {
		case "SET":
			s.Set(entry.Key, entry.Value)
		case "DEL":
			s.Delete(entry.Key)
		default:
			return nil, fmt.Errorf("unknown operation in WAL: %s", entry.Op)
		}
	}

	w, err := wal.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL: %w", err)
	}

	return &Engine{store: s, wal: w}, nil
}

func (e *Engine) Set(key, value string) error {
	entry := wal.Entry{
		Op:    "SET",
		Key:   key,
		Value: value,
	}

	err := e.wal.Write(entry)
	if err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}

	e.store.Set(key, value)
	return nil
}

func (e *Engine) Delete(key string) error {
	entry := wal.Entry{
		Op:  "DEL",
		Key: key,
	}

	err := e.wal.Write(entry)
	if err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}

	e.store.Delete(key)
	return nil
}

func (e *Engine) Get(key string) (string, bool) {
	return e.store.Get(key)
}

func (e *Engine) Close() error {
	return e.wal.Close()
}
