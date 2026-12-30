package service

import (
	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/merge"
)

// Read builds one page of u's feed:
//
//  1. take ids from the pre-computed feed (pushed posts);
//  2. take recent ids of every followee that is not pushed (pulled posts);
//  3. merge the sorted lists;
//  4. "hydrate": fetch bodies and counters for the ids on this page only.
//
// The cursor is the id of the last post seen. Unlike "offset=10" it does not
// shift when new posts arrive at the top, so pages never repeat posts.
func (f *Feed) Read(u domain.UserID, cursor domain.PostID, limit int) domain.Page {
	following := f.Graph.Following(u)
	var lists [][]domain.PostID

	if f.cfg.Strategy != Pull {
		if f.Feeds.Create(u) { // cold feed: first visit or back after a long time
			// Create first, fill second: a post fanned out in between is
			// inserted into the feed rather than lost.
			f.warm(u, following)
		}
		pushed, _ := f.Feeds.Before(u, cursor, limit)
		lists = append(lists, pushed)
	} else {
		following = append([]domain.UserID{u}, following...)
	}
	for _, a := range following {
		if !f.isPulled(a) {
			continue
		}
		var ids []domain.PostID
		for _, id := range f.Posts.RecentByAuthor(a, f.cfg.FeedLength) {
			if cursor == 0 || id < cursor {
				ids = append(ids, id)
				if len(ids) == limit {
					break
				}
			}
		}
		lists = append(lists, ids)
	}
	return f.hydrate(u, merge.Newest(lists, limit), limit)
}

func (f *Feed) warm(u domain.UserID, following []domain.UserID) {
	lists := [][]domain.PostID{f.Posts.RecentByAuthor(u, f.cfg.FeedLength)}
	for _, a := range following {
		if !f.isPulled(a) {
			lists = append(lists, f.Posts.RecentByAuthor(a, f.cfg.FeedLength))
		}
	}
	for _, id := range merge.Newest(lists, f.cfg.FeedLength) {
		f.Feeds.Insert(u, id)
	}
}

// hydrate turns ids into posts. Deleted posts and muted authors are filtered
// here, at read time, so that neither needs millions of feeds to be rewritten.
func (f *Feed) hydrate(u domain.UserID, ids []domain.PostID, limit int) domain.Page {
	var page domain.Page
	if len(ids) == 0 {
		return page
	}
	posts := f.Posts.Get(ids)
	muted := f.Graph.Muted(u)
	for _, id := range ids {
		p, ok := posts[id]
		if !ok || muted[p.Author] {
			continue
		}
		page.Items = append(page.Items, domain.FeedItem{Post: p, Likes: f.Counters.Likes(id), LikedByMe: f.Counters.Liked(id, u)})
	}
	if len(ids) == limit { // the cursor follows ids, not survivors of filtering
		page.Next = ids[len(ids)-1]
	}
	return page
}
