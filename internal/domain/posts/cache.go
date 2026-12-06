package posts

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type listingRepository interface {
	All(context.Context) ([]Post, error)
}

type listingStore interface {
	Get(context.Context, string) ([]byte, bool, error)
	Set(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, string) error
}

const listingCacheKey = "posts:listing"

// ListingCache stores public post data, never session-specific rendered HTML.
type ListingCache struct {
	repository listingRepository
	store      listingStore
	ttl        time.Duration
}

func NewListingCache(repository listingRepository, store listingStore, ttl time.Duration) *ListingCache {
	return &ListingCache{repository: repository, store: store, ttl: ttl}
}

// All reuses a recent post listing to avoid querying the database on every listing request
func (cache *ListingCache) All(ctx context.Context) ([]Post, error) {
	// DONE: Read listingCacheKey from Valkey using cache.store.Get; decode cached JSON into posts if found.
	// On a missing key, call cache.repository.All(ctx) to load rows from the posts table.
	// Encode the posts as JSON and store them in Valkey using cache.store.Set with cache.ttl.
	// Valkey manages expiration - we don't need to keep track of this in our application code.

	// Try cache
	data, found, err := cache.store.Get(ctx, listingCacheKey)
	// Handle cache error
	if err != nil {
		return nil, err
	}
	// If cache found
	if found {
		fmt.Println("CACHE HIT")
		// Create a slice
		var posts []Post
		// Decode
		if err := json.Unmarshal(data, &posts); err != nil {
			return nil, err
		}
		// Return cache posts
		return posts, nil
	}
	// If cache not found, load from database
	fmt.Println("CACHE MISS")
	posts, err := cache.repository.All(ctx)
	if err != nil {
		return nil, err
	}
	// Convert to JSON
	data, err = json.Marshal(posts)
	if err != nil {
		return nil, err
	}
	// Store in cache with TTL
	if err := cache.store.Set(ctx, listingCacheKey, data, cache.ttl); err != nil {
		return nil, err
	}
	// Return posts
	return posts, nil
}

// Invalidate makes the next listing request reload posts after a mutation
func (cache *ListingCache) Invalidate(ctx context.Context) error {
	return cache.store.Delete(ctx, listingCacheKey)
}
