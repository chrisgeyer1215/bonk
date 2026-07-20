package bonk

import (
	"github.com/chrisgeyer1215/bonk/proto"
)

// Element represents a DOM element on a page.
type Element struct {
	page     *Page
	objectID proto.RemoteObjectID
	selector string
}
