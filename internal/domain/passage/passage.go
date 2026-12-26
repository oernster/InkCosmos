// Package passage is what the atlas says in words of others: whole sentences of
// a Wikipedia article at a recorded revision, unchanged (FR-011).
package passage

import "remarkablepro-common/domain/passage"

// Passage is what is said about one thing and the article it is from.
type Passage = passage.Passage

// Book is every passage by the key of what it is about.
type Book struct {
	Events, Planets, Lives, Stars, Ahead, Galaxies, Sky map[string]Passage
}
