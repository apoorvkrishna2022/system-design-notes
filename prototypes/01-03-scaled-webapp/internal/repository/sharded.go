package repository

import (
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/hashring"
)

// Sharded splits users over several independent repositories. All of one
// user's posts live on one shard, so reading a profile touches one shard.
type Sharded struct {
	Part   hashring.Partitioner
	Shards []PostRepository
}

func (s *Sharded) Write(p domain.Post) (int, error) {
	return s.Shards[s.Part.Shard(p.User)].Write(p)
}

func (s *Sharded) Read(user string, limit, minLSN int) []domain.Post {
	return s.Shards[s.Part.Shard(user)].Read(user, limit, minLSN)
}
