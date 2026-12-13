# Go Key-Value Store

A small in-memory key-value store written in Go. It stores string keys and values, supports concurrent access, and protects its data with a read-write mutex.

## Operations

- `NewStore()` creates an empty store.
- `Set(key, value)` adds or updates a value.
- `Get(key)` returns the value and whether the key exists.
- `Delete(key)` removes a key if it exists.

## Example

```go
store := NewStore()
store.Set("language", "Go")

if value, ok := store.Get("language"); ok {
    fmt.Println(value)
}
```

The store is in memory, so its contents are lost when the program exits.
