package cache

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestCache_SetGet(t *testing.T) {
	c := &Cache{ttl: time.Minute}

	c.Set("key1", "value1")
	c.Set("key2", 42)

	v, ok := c.Get("key1")
	if !ok || v != "value1" {
		t.Errorf("Get(key1) = %v, %v; want value1, true", v, ok)
	}

	v, ok = c.Get("key2")
	if !ok || v != 42 {
		t.Errorf("Get(key2) = %v, %v; want 42, true", v, ok)
	}

	v, ok = c.Get("missing")
	if ok || v != nil {
		t.Errorf("Get(missing) = %v, %v; want nil, false", v, ok)
	}
}

func TestCache_Expiration(t *testing.T) {
	c := &Cache{ttl: 10 * time.Millisecond}

	c.Set("key", "value")

	v, ok := c.Get("key")
	if !ok || v != "value" {
		t.Fatalf("Get(key) = %v, %v; want value, true", v, ok)
	}

	time.Sleep(15 * time.Millisecond)

	v, ok = c.Get("key")
	if ok || v != nil {
		t.Errorf("Get(key) after expiry = %v, %v; want nil, false", v, ok)
	}
}

func TestCache_GetOrSet(t *testing.T) {
	c := &Cache{ttl: time.Minute}

	calls := 0
	fn := func() (any, error) {
		calls++
		return "computed", nil
	}

	v, err := c.GetOrSet("key", fn)
	if err != nil || v != "computed" || calls != 1 {
		t.Errorf("GetOrSet = %v, %v, calls=%d; want computed, nil, 1", v, err, calls)
	}

	// second call should use cache
	v, err = c.GetOrSet("key", fn)
	if err != nil || v != "computed" || calls != 1 {
		t.Errorf("GetOrSet cached = %v, %v, calls=%d; want computed, nil, 1", v, err, calls)
	}
}

func TestCache_GetOrSet_Error(t *testing.T) {
	c := &Cache{ttl: time.Minute}

	errTest := errors.New("compute failed")
	fn := func() (any, error) {
		return nil, errTest
	}

	v, err := c.GetOrSet("key", fn)
	if err != errTest || v != nil {
		t.Errorf("GetOrSet = %v, %v; want nil, %v", v, err, errTest)
	}

	// should not cache errors
	_, ok := c.Get("key")
	if ok {
		t.Error("error result was cached")
	}
}

func TestCache_Concurrent(t *testing.T) {
	c := &Cache{ttl: time.Minute}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Set("key", i)
			c.Get("key")
		}(i)
	}
	wg.Wait()

	_, ok := c.Get("key")
	if !ok {
		t.Error("concurrent access failed")
	}
}
