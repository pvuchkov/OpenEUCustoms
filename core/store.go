package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

type Store struct{ Path string }

func NewID() string { var b [12]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (s Store) transaction(fn func(*bolt.Tx) error) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0700); err != nil {
		return err
	}
	db, err := bolt.Open(s.Path, 0600, &bolt.Options{Timeout: 2 * time.Second})
	if err != nil {
		return err
	}
	defer db.Close()
	return db.Update(fn)
}
func (s Store) put(bucket, id string, v any) error {
	if id == "" {
		return errors.New("empty record ID")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.transaction(func(tx *bolt.Tx) error {
		k, e := tx.CreateBucketIfNotExists([]byte(bucket))
		if e != nil {
			return e
		}
		return k.Put([]byte(id), b)
	})
}
func (s Store) SaveDraft(d Draft) error     { return s.put("drafts", d.ID, d) }
func (s Store) SaveProfile(p Profile) error { return s.put("profiles", p.ID, p) }
func records[T any](s Store, bucket string) ([]T, error) {
	out := []T{}
	err := s.transaction(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		if b == nil {
			return nil
		}
		return b.ForEach(func(_, data []byte) error {
			var v T
			if e := json.Unmarshal(data, &v); e != nil {
				return e
			}
			out = append(out, v)
			return nil
		})
	})
	return out, err
}
func (s Store) Drafts() ([]Draft, error)     { return records[Draft](s, "drafts") }
func (s Store) Profiles() ([]Profile, error) { return records[Profile](s, "profiles") }

// Next reserves a sequence for a national numbering scheme across local processes.
func (s Store) Next(scope string, limit uint64) (uint64, error) {
	var n uint64
	err := s.transaction(func(tx *bolt.Tx) error {
		b, e := tx.CreateBucketIfNotExists([]byte("sequences"))
		if e != nil {
			return e
		}
		seq, e := b.CreateBucketIfNotExists([]byte(scope))
		if e != nil {
			return e
		}
		if seq.Sequence() >= limit {
			return fmt.Errorf("sequence exhausted")
		}
		n, e = seq.NextSequence()
		return e
	})
	return n, err
}

// Observe advances a local counter when an existing reference is imported.
func (s Store) Observe(scope string, value uint64) error {
	return s.transaction(func(tx *bolt.Tx) error {
		root, e := tx.CreateBucketIfNotExists([]byte("sequences"))
		if e != nil {
			return e
		}
		b, e := root.CreateBucketIfNotExists([]byte(scope))
		if e != nil {
			return e
		}
		if value > b.Sequence() {
			return b.SetSequence(value)
		}
		return nil
	})
}
