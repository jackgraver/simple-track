// Package mediatype is the kinds of media item. Both the media module and its lookup sources use
// it, so it sits below them.
package mediatype

type Type string

const (
	Movie   Type = "movie"
	TV      Type = "tv"
	Book    Type = "book"
	Game    Type = "game"
	Anime   Type = "anime"
	Comic   Type = "comic"
	Album   Type = "album"
	Podcast Type = "podcast"
	Other   Type = "other"
)

var All = []Type{Movie, TV, Book, Game, Anime, Comic, Album, Podcast, Other}
