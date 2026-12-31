// Package label turns a photo of a wine label into text. It knows nothing about bottles, the database or web pages.
package label

import "errors"

// Reading is the text on one label. An empty string or a zero Vintage means that nothing was read.
type Reading struct {
	Producer string
	Wine     string
	Cuvee    string
	Region   string
	Vintage  int
}

// Back is what a back label says. Zero and an empty list mean that it is not printed there. The vintage and the grapes are asked
// about for a wine, the size and the age for any other bottle.
type Back struct {
	Vintage int
	Grapes  []string
	Alcohol float64 // percent by volume
	Size    float64 // in centilitres
	Age     int     // years
}

// Origin is what kind of wine a name stands for and where it is from, in English. An empty field is not known.
type Origin struct {
	Kind    string // one of kinds
	Country string // one of countries
	Sure    bool   // a person has said it, and not the model
}

// ErrUnavailable means that the model is off, still loading, or was stopped in the middle of a call.
// Any other error from Read means that the model answered badly or too slowly.
var ErrUnavailable = errors.New("label: model unavailable")
