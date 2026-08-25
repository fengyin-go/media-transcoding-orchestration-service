package mediastate

type Preset interface {
	Allow(string) bool
	AddRule(string)
}
type MapPreset struct{ rules map[string]bool }

func (p *MapPreset) Allow(value string) bool { return p != nil && p.rules[value] }
func (p *MapPreset) AddRule(value string)    { p.rules[value] = true }
func LoadPreset(enabled bool) Preset {
	if !enabled {
		var policy *MapPreset
		return policy
	}
	return &MapPreset{}
}
