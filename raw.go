package phone

import "slices"

// RawNumber is a phone number as the user typed it, with its country, for a
// model that shows users their number the way they wrote it. Tag the model's
// field with db:",embed" to store it in two columns, such as phone_number
// and phone_country for a field named Phone.
type RawNumber struct {
	Number  string `json:"number"`
	Country string `json:"country"`
}

// Parse parses the number with [Parse], trying its Country first, then
// countries.
func (r RawNumber) Parse(countries ...string) (Number, error) {
	return Parse(r.Number, slices.Concat([]string{r.Country}, countries)...)
}
