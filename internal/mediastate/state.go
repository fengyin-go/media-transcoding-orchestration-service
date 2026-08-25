package mediastate

import "errors"

var ErrBuild = errors.New("stream descriptor build failed")

type EncodingProfile struct {
	ID    string
	Ready bool
}
type ProfileBuilder struct {
	objects map[string]*EncodingProfile
	index   map[string]bool
}

func NewBuilder() *ProfileBuilder {
	return &ProfileBuilder{objects: map[string]*EncodingProfile{}, index: map[string]bool{}}
}
func (b *ProfileBuilder) Assemble(id string, fail bool) *EncodingProfile {
	value := &EncodingProfile{ID: id}
	if fail {
		panic(ErrBuild)
	}
	value.Ready = true
	b.objects[id] = value
	b.index[id] = true
	return value
}
func (b *ProfileBuilder) Remove(id string) {
	delete(b.objects, id)
	delete(b.index, id)
}
func (b *ProfileBuilder) Lookup(id string) (*EncodingProfile, bool) {
	value, ok := b.objects[id]
	return value, ok
}
func (b *ProfileBuilder) CachedCount() int { return len(b.index) }
