package cache

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

// func TestDjb33(t *testing.T) {
// }

var shardedKeys = []string{
	"f",
	"fo",
	"foo",
	"barf",
	"barfo",
	"foobar",
	"bazbarf",
	"bazbarfo",
	"bazbarfoo",
	"foobarbazq",
	"foobarbazqu",
	"foobarbazquu",
	"foobarbazquux",
}

func TestShardedCache(t *testing.T) {
	tc := unexportedNewSharded(DefaultExpiration, 0, 13)
	for _, v := range shardedKeys {
		tc.Set(v, "value", DefaultExpiration)
	}
}

func BenchmarkShardedCacheGetExpiring(b *testing.B) {
	benchmarkShardedCacheGet(b, 5*time.Minute)
}

func BenchmarkShardedCacheGetNotExpiring(b *testing.B) {
	benchmarkShardedCacheGet(b, NoExpiration)
}

func benchmarkShardedCacheGet(b *testing.B, exp time.Duration) {
	b.StopTimer()
	tc := unexportedNewSharded(exp, 0, 10)
	tc.Set("foobarba", "zquux", DefaultExpiration)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		tc.Get("foobarba")
	}
}

func BenchmarkShardedCacheGetManyConcurrentExpiring(b *testing.B) {
	benchmarkShardedCacheGetManyConcurrent(b, 5*time.Minute)
}

func BenchmarkShardedCacheGetManyConcurrentNotExpiring(b *testing.B) {
	benchmarkShardedCacheGetManyConcurrent(b, NoExpiration)
}

func benchmarkShardedCacheGetManyConcurrent(b *testing.B, exp time.Duration) {
	b.StopTimer()
	n := 10000
	tsc := unexportedNewSharded(exp, 0, 20)
	keys := make([]string, n)
	for i := 0; i < n; i++ {
		k := "foo" + strconv.Itoa(i)
		keys[i] = k
		tsc.Set(k, "bar", DefaultExpiration)
	}
	each := b.N / n
	wg := new(sync.WaitGroup)
	wg.Add(n)
	for _, v := range keys {
		go func(k string) {
			for j := 0; j < each; j++ {
				tsc.Get(k)
			}
			wg.Done()
		}(v)
	}
	b.StartTimer()
	wg.Wait()
}

// TestDjb33RemainderFinalByte verifies that djb33 mixes the final byte of a
// key into the hash for every remainder length. The unrolled loop consumes
// four bytes per iteration and the switch below it used to mix one byte too
// few for remainders 2, 3 and 4, so keys of the same length differing only in
// their last byte hashed identically and always landed in the same shard.
// (Remainder 1 is fixed by open PR #197 and is intentionally not asserted
// here, so this test stays independent of that PR.)
func TestDjb33RemainderFinalByte(t *testing.T) {
	seed := uint32(12345)
	pairs := [][2]string{
		{"ab", "ac"},             // len 2, remainder 2
		{"abc", "abd"},           // len 3, remainder 3
		{"abcd", "abce"},         // len 4, remainder 4
		{"abcdef", "abcdeg"},     // len 6, remainder 2
		{"abcdefg", "abcdefh"},   // len 7, remainder 3
		{"abcdefgh", "abcdefgi"}, // len 8, remainder 4
	}
	for _, p := range pairs {
		if djb33(seed, p[0]) == djb33(seed, p[1]) {
			t.Errorf("djb33(%q) == djb33(%q): keys differing only in the final byte must hash differently", p[0], p[1])
		}
	}

	// Same-length keys differing only in the last byte must spread across
	// shards instead of all landing in one bucket.
	sc := &shardedCache{seed: seed, m: 10, cs: make([]*cache, 10)}
	for i := range sc.cs {
		sc.cs[i] = &cache{defaultExpiration: DefaultExpiration, items: map[string]Item{}}
	}
	buckets := map[*cache]bool{}
	for i := 0; i < 10; i++ {
		buckets[sc.bucket("user:"+strconv.Itoa(i))] = true
	}
	if len(buckets) < 2 {
		t.Errorf("keys user:0..user:9 all landed in one shard; want them spread across shards")
	}
}
