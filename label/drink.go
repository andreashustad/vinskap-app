package label

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Drink is what the label of a bottle that is not wine says.
type Drink struct {
	Maker   string
	Name    string
	Kind    string  // one of DrinkKinds, or empty
	Age     int     // years, 0 when none is printed
	Alcohol float64 // percent by volume, 0 when none is printed or known
}

// DrinkKinds are the kinds that do not belong on a wine shelf, in the words of the model.
var DrinkKinds = []string{"whisky", "gin", "rum", "vodka", "aquavit", "tequila", "cognac or brandy", "liqueur", "beer or cider", "other spirit"}

// Boxed is wine from a box. The model is not asked about it, a person says it: a box stands open and is emptied like the others.
const Boxed = "boxed wine"

// Both prompts were measured on 2026-12-23 on 12 photos of spirits and 55 wine labels: no wine was taken for something
// else, all 12 spirits were seen, 11 with the right kind, and all 12 names and ages were right.
// The percentage, on the 56 bottles of the owner the same day: qwen3.6-35b-a3b had all 31 that can be read in the photo right.
// It invented one, on a bottle without a label. The model on the PC invents more, so its answer is not used. Do not reword without measuring.
const (
	kindPrompt = "What kind of drink is in the bottle or box in the middle of this photo? Go by what is printed on its label. " +
		"Champagne and other sparkling wines are wine."
	kindSchema = `{"type":"object","properties":{"kind":{"type":"string","enum":["wine","whisky","gin","rum","vodka","aquavit","tequila",` +
		`"cognac or brandy","liqueur","beer or cider","other spirit","alcohol-free"]}},"required":["kind"],"additionalProperties":false}`

	drinkPrompt = "Read the label of the bottle or box in the middle of this photo. It is a spirit, not a wine. Ignore other bottles. Report only what is printed. " +
		"maker is the distillery or brand. name is what tells this bottle apart from others by the same maker, without the kind of drink. " +
		"age is the number of years it is aged, or null if it is not printed; a founding year is not an age. alcohol is the percentage by volume, or null if it is not printed."
	drinkSchema = `{"type":"object","properties":{"maker":{"type":["string","null"]},"name":{"type":["string","null"]},` +
		`"age":{"type":["integer","null"]},"alcohol":{"type":["number","null"]}},"required":["maker","name","age","alcohol"],"additionalProperties":false}`
)

// Kind asks what is in the bottle. Empty means wine, something without alcohol, or an answer that is not on the list:
// those stay with the wines.
func (c *Client) Kind(ctx context.Context, jpeg []byte) (string, error) {
	full, _, err := c.look(ctx, jpeg, kindPrompt, kindSchema)
	if err != nil {
		return "", err
	}
	var got *struct{ Kind string }
	if json.Unmarshal([]byte(full), &got) != nil || got == nil {
		return "", errAnswer
	}
	if !slices.Contains(DrinkKinds, got.Kind) {
		return "", nil
	}
	return got.Kind, nil
}

// ReadDrink reads the label of a bottle that is not wine. The kind is not in the answer, see Kind.
func (c *Client) ReadDrink(ctx context.Context, jpeg []byte) (d Drink, err error) {
	full, _, err := c.look(ctx, jpeg, drinkPrompt, drinkSchema)
	if err != nil {
		return d, err
	}
	var got *struct {
		Maker, Name string
		Age         int
		Alcohol     float64
	}
	if json.Unmarshal([]byte(full), &got) != nil || got == nil {
		return d, errAnswer
	}
	d = Drink{Maker: clean(got.Maker), Name: clean(got.Name)}
	if got.Age > 0 && got.Age <= 100 {
		d.Age = got.Age
		// The age has its own line: "18 Years Old" is not a name.
		again := regexp.MustCompile(fmt.Sprintf(`(?i)\b%d\s*(years?|yrs?|år)(\s+old)?(\W|$)`, d.Age))
		d.Name = strings.Join(strings.Fields(again.ReplaceAllString(d.Name, " ")), " ")
	}
	if d.Maker != "" && (onlyKind(d.Name) || strings.EqualFold(d.Name, d.Maker)) {
		name := strings.Fields(strings.ToLower(d.Name))
		d.Name = "" // the maker is the name: Talisker, and not Single Malt Scotch Whisky
		if slices.Contains(name, "islay") && !slices.Contains(name, "blended") && !strings.Contains(strings.ToLower(d.Maker), "islay") {
			d.Name = Islay
		}
	}
	if c.hosted != nil && d.Maker+d.Name != "" && got.Alcohol > 0 && got.Alcohol <= 100 {
		d.Alcohol = got.Alcohol
	}
	return d, nil
}

// Islay is the name that ReadDrink gives a whisky when the label says no more than its maker and this area. It is worth a name
// only when the maker does not already say it, and tells nothing about a blend.
const Islay = "Islay"

// kindWords are printed on many labels, and tell no bottle from another.
var kindWords = strings.Fields("single malt blended scotch irish kentucky straight bourbon whisky whiskey highland speyside islay orkney lowland island " +
	"aged years year old ten twelve fourteen fifteen sixteen eighteen twenty the")

func onlyKind(name string) bool {
	return !slices.ContainsFunc(strings.Fields(strings.ToLower(name)), func(w string) bool { return !slices.Contains(kindWords, w) })
}
