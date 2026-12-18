package trie

import (
	"bytes"
	"encoding/json"
	"errors"
)

// MarshalJSON encodes t as an array of key-value entries. Entry order is
// unspecified.
func (t Trie[K, V]) MarshalJSON() ([]byte, error) {
	type entry struct {
		Key   json.RawMessage `json:"key"`
		Value V               `json:"value"`
	}
	entries := make([]entry, 0, t.Len())
	var marshalErr error
	t.All(func(key []K, value V) bool {
		encodedKey, err := marshalKey(key)
		if err != nil {
			marshalErr = err
			return false
		}
		entries = append(entries, entry{
			Key:   encodedKey,
			Value: value,
		})
		return true
	})
	if marshalErr != nil {
		return nil, marshalErr
	}
	return json.Marshal(entries)
}

// UnmarshalJSON decodes an array of key-value entries into t. Duplicate keys
// use the last entry. If decoding fails, t is left unchanged.
func (t *Trie[K, V]) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '[' {
		return errors.New("trie: expected a JSON array")
	}

	var entries []struct {
		Key   json.RawMessage `json:"key"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}

	decoded := New[K, V]()
	for _, entry := range entries {
		if len(entry.Key) == 0 || entry.Key[0] != '[' {
			return errors.New("trie: entry key must be a JSON array")
		}
		key, err := unmarshalKey[K](entry.Key)
		if err != nil {
			return err
		}
		var value V
		if err := json.Unmarshal(entry.Value, &value); err != nil {
			return err
		}
		decoded.Put(key, value)
	}
	*t = *decoded
	return nil
}

func marshalKey[K comparable](key []K) (json.RawMessage, error) {
	encoded := []byte{'['}
	for i, token := range key {
		if i != 0 {
			encoded = append(encoded, ',')
		}
		part, err := json.Marshal(token)
		if err != nil {
			return nil, err
		}
		encoded = append(encoded, part...)
	}
	encoded = append(encoded, ']')
	return encoded, nil
}

func unmarshalKey[K comparable](data []byte) ([]K, error) {
	var tokens []json.RawMessage
	if err := json.Unmarshal(data, &tokens); err != nil {
		return nil, err
	}
	key := make([]K, len(tokens))
	for i, token := range tokens {
		if err := json.Unmarshal(token, &key[i]); err != nil {
			return nil, err
		}
	}
	return key, nil
}
