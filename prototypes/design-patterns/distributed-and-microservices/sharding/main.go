// Sharding: split an orders table by user id.
package main

import "fmt"

const users = 10000

func load(r Router, n int) *ShardedRepository {
	s := NewShardedRepository(r, n)
	for i := range users {
		s.Add(fmt.Sprintf("user%05d", i), 1)
	}
	return s
}

func main() {
	fmt.Println("WITHOUT sharding: one database holds all", users, "users and takes all writes.")
	fmt.Println("WITH sharding:")
	rng := Range{Bounds: []string{"user02500", "user05000", "user07500"}}
	fmt.Println("   hash   :", load(Modulo{4}, 4).Sizes())
	s := load(rng, 4)
	fmt.Println("   range  :", s.Sizes())
	for i := range 1000 {
		s.Add(fmt.Sprintf("user%05d", users+i), 1)
	}
	fmt.Println("   range after 1000 new sequential ids:", s.Sizes(), "<- hot last shard")

	m := load(Modulo{4}, 4)
	fmt.Printf("adding a 5th shard, modulo   : %d of %d rows move\n", m.Reshard(Modulo{5}, 5), users)
	d := NewDirectory(1024, 4)
	ds := load(d, 4)
	fmt.Printf("adding a 5th shard, directory: %d of %d rows move\n", ds.Reshard(d.AddShard(), 5), users)
	fmt.Println("   sizes:", ds.Sizes(), "| one user (1 shard):", ds.Get("user00042"), "| total (all shards):", ds.Total())
}
