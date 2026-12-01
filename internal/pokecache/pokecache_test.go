package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddRetrieve(t *testing.T) {
	myCache := NewCache(5 * time.Second)
	key := "dumb"
	val := []byte("jacket")
	myCache.Add(key, val)
	holder, ok := myCache.Get(key)
	if !ok {
		t.Fatalf("expected key %q to be found", key)
	}

	if !bytes.Equal(holder, val) {
		t.Errorf("expected %q but got %q", val, holder)
	}
}

func TestGetAbsent(t *testing.T) {
	myCache := NewCache(5 * time.Second)
	key := "goblin"
	_, ok := myCache.Get(key)
	if ok {
		t.Errorf("returns value never entered")
	}
}

func TestAddTwice(t *testing.T) {
	myCache := NewCache(5 * time.Second)
	key := "zombie"
	valueOne := []byte("slam")
	valueTwo := []byte("bite")
	myCache.Add(key, valueOne)
	myCache.Add(key, valueTwo)
	holder, ok := myCache.Get(key)
	if !ok {
		t.Fatalf("values not adding or overwrite deletes entirely")
	}
	if !bytes.Equal(holder, valueTwo) {
		t.Errorf("Add function does not overwrite correctly")
	}
}

func TestTwoKeys(t *testing.T) {
	myCache := NewCache(5 * time.Second)
	keyOne := "Medusa"
	keyTwo := "Minotaur"
	valueOne := []byte("Petrify")
	valueTwo := []byte("Greataxe")
	myCache.Add(keyOne, valueOne)
	myCache.Add(keyTwo, valueTwo)
	holder1, ok := myCache.Get(keyOne)
	holder2, okTwo := myCache.Get(keyTwo)
	if !ok {
		t.Errorf("not adding or not retrieving data")
	}
	if !okTwo {
		t.Errorf("second entry not added or being retrieved")
	}
	if !bytes.Equal(holder1, valueOne) {
		t.Errorf("error when adding multiple entries, first entry")
	}
	if !bytes.Equal(holder2, valueTwo) {
		t.Errorf("error when adding multiple entries, second entry")
	}
}

func TestFreshStay(t *testing.T) {
	myCache := NewCache(50 * time.Second)
	keyOne := "Cockroach"
	valueOne := []byte("Disease")
	myCache.Add(keyOne, valueOne)
	holder1, ok := myCache.Get(keyOne)
	if !ok {
		t.Errorf("not adding or not retrieving data with long wait")
	}	
	if !bytes.Equal(holder1, valueOne) {
		t.Errorf("mismatch on long wait")
	}
}

func TestOldEntriesGone(t *testing.T) {
	myCache := NewCache(10 * time.Millisecond)
	keyOne := "Cockroach"
	valueOne := []byte("Disease")
	myCache.Add(keyOne, valueOne)
	time.Sleep(2 * time.Second)	
	_, ok := myCache.Get(keyOne)
	if ok {
		t.Errorf("old entries not deleted")
	}
}