package fs

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"testing"
	"time"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

type CacheSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&CacheSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *CacheSuite) TestCache(c *C) {
	cache, err := New(Config{
		ValidationRegexp:  `^[a-z0-9]$`,
		DefaultExpiration: 2 * time.Second,
		CleanupInterval:   time.Second,
		Dir:               c.MkDir(),
	})

	c.Assert(err, IsNil)
	c.Assert(cache, NotNil)

	cache.Set("1", "TEST")
	cache.Set("2", "TEST")
	cache.Set("3", "TEST", time.Minute)

	c.Assert(cache.Size(), Equals, 3)

	c.Assert(cache.Get("1"), Equals, "TEST")
	c.Assert(cache.Get("2"), Equals, "TEST")

	c.Assert(cache.Has("2"), Equals, true)
	c.Assert(cache.Has("4"), Equals, false)

	item, exp := cache.GetWithExpiration("1")

	c.Assert(item, Equals, "TEST")
	c.Assert(exp.IsZero(), Not(Equals), true)

	cache.Delete("1")

	c.Assert(cache.Get("1"), Equals, nil)
	c.Assert(cache.GetExpiration("3").IsZero(), Not(Equals), true)

	cache2, err := New(Config{
		DefaultExpiration: time.Second,
		Dir:               c.MkDir(),
	})

	c.Assert(err, IsNil)
	c.Assert(cache2, NotNil)

	cache2.Set("1", "TEST")
	cache2.Set("2", "TEST")
	cache2.Set("3", "TEST", time.Minute)

	time.Sleep(3 * time.Second)

	item, _ = cache.GetWithExpiration("2")

	c.Assert(cache.Get("2"), Equals, nil)
	c.Assert(item, Equals, nil)

	c.Assert(cache.Expired(), Equals, 0)
	c.Assert(cache2.Expired(), Equals, 2)
	c.Assert(cache2.Get("1"), Equals, nil)
	c.Assert(cache2.Expired(), Equals, 1)
	item, expr := cache2.GetWithExpiration("2")
	c.Assert(item, IsNil)
	c.Assert(expr.IsZero(), Equals, true)

	c.Assert(cache.Flush(), Equals, true)
	c.Assert(cache.Invalidate(), Equals, false)

	cache.Stop()

	time.Sleep(time.Second)
}

func (s *CacheSuite) TestIterators(c *C) {
	cache, err := New(Config{Dir: c.MkDir()})

	c.Assert(err, IsNil)
	c.Assert(cache, NotNil)

	cache.Set("1", "TEST")

	for k := range cache.Keys {
		c.Assert(k, Equals, "1")
	}

	for k, v := range cache.All {
		c.Assert(k, Equals, "1")
		c.Assert(v, Equals, "TEST")
	}

	cache.Set("2", "TEST")

	for range cache.Keys {
		break
	}

	for range cache.All {
		break
	}
}

func (s *CacheSuite) TestNil(c *C) {
	var cache *Cache

	c.Assert(func() { cache.Set("1", "TEST") }, NotPanics)
	c.Assert(func() { cache.Delete("1") }, NotPanics)
	c.Assert(func() { cache.Flush() }, NotPanics)

	c.Assert(cache.Size(), Equals, 0)
	c.Assert(cache.Expired(), Equals, 0)
	c.Assert(cache.Get("1"), Equals, nil)
	c.Assert(cache.Has("1"), Equals, false)
	c.Assert(cache.GetExpiration("1").IsZero(), Equals, true)
	c.Assert(cache.Invalidate(), Equals, false)

	cache.Stop()

	item, exp := cache.GetWithExpiration("1")
	c.Assert(item, Equals, nil)
	c.Assert(exp.IsZero(), Equals, true)

	c.Assert(func() {
		for range cache.Keys {
		}
		for range cache.All {
		}
	}, NotPanics)
}

func (s *CacheSuite) TestErrors(c *C) {
	cache, err := New(Config{Dir: c.MkDir()})

	c.Assert(err, IsNil)
	c.Assert(cache, NotNil)

	c.Assert(cache.Set("1", "TEST"), Equals, true)
	os.WriteFile(cache.dir+"/1", []byte("0000"), 0600)
	c.Assert(readItem(cache.dir+"/1"), IsNil)
	c.Assert(readItem(cache.dir+"/2"), IsNil)

	cache.dir = "/_unknown_"

	c.Assert(cache.Set("1", "TEST"), Equals, false)
}

func (s *CacheSuite) TestConfig(c *C) {
	_, err := New(Config{DefaultExpiration: 1})

	c.Assert(err.Error(), Equals, "invalid configuration: expiration is too short (< 1s)")

	_, err = New(Config{DefaultExpiration: time.Minute, CleanupInterval: 1})

	c.Assert(err.Error(), Equals, "invalid configuration: cleanup interval is too short (< 1s)")

	_, err = New(Config{DefaultExpiration: time.Minute, CleanupInterval: time.Minute, Dir: "_unknown_"})

	c.Assert(err.Error(), Equals, "invalid configuration: can't use given directory for cache: directory _unknown_ doesn't exist or is not accessible")
}
