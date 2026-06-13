package leanpub

// Book is the exported record type for a Leanpub book.
type Book struct {
	Slug        string  `json:"slug"`
	Title       string  `json:"title"`
	Subtitle    string  `json:"subtitle"`
	URL         string  `json:"url"`
	ImageURL    string  `json:"image_url"`
	Description string  `json:"short_description"`
	MinPrice    float64 `json:"minimum_price"`
	SugPrice    float64 `json:"suggested_price"`
	PageCount   int     `json:"page_count_current"`
	Copies      int     `json:"total_copies_sold"`
	Rating      float64 `json:"average_rating"`
	NumRatings  int     `json:"num_ratings"`
	Authors     string  `json:"author_string"`
	Category    string  `json:"category_id"`
}

// Category is a static Leanpub category entry.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// bookWire is the raw JSON shape returned by both leanpub endpoints.
type bookWire struct {
	Slug             string  `json:"slug"`
	Title            string  `json:"title"`
	Subtitle         string  `json:"subtitle"`
	URL              string  `json:"url"`
	ImageURL         string  `json:"image_url"`
	ShortDescription string  `json:"short_description"`
	MinimumPrice     float64 `json:"minimum_price"`
	SuggestedPrice   float64 `json:"suggested_price"`
	PageCount        int     `json:"page_count_current"`
	TotalCopiesSold  int     `json:"total_copies_sold"`
	AverageRating    float64 `json:"average_rating"`
	NumRatings       int     `json:"num_ratings"`
	AboutTheBook     string  `json:"about_the_book"`
	AuthorString     string  `json:"author_string"`
	CategoryID       string  `json:"category_id"`
}

// bookstoreResponse is the wire type for the /bookstore.json endpoint.
type bookstoreResponse struct {
	Books       []bookWire `json:"books"`
	TotalCount  int        `json:"total_count"`
	PageCount   int        `json:"page_count"`
	CurrentPage int        `json:"current_page"`
	PerPage     int        `json:"per_page"`
}

// wireToBook converts a raw API book into the exported Book type.
func wireToBook(w bookWire) Book {
	u := w.URL
	if u == "" && w.Slug != "" {
		u = "https://leanpub.com/" + w.Slug
	}
	desc := w.ShortDescription
	if desc == "" {
		desc = w.AboutTheBook
	}
	return Book{
		Slug:        w.Slug,
		Title:       w.Title,
		Subtitle:    w.Subtitle,
		URL:         u,
		ImageURL:    w.ImageURL,
		Description: desc,
		MinPrice:    w.MinimumPrice,
		SugPrice:    w.SuggestedPrice,
		PageCount:   w.PageCount,
		Copies:      w.TotalCopiesSold,
		Rating:      w.AverageRating,
		NumRatings:  w.NumRatings,
		Authors:     w.AuthorString,
		Category:    w.CategoryID,
	}
}

// staticCategories is the embedded category list.
var staticCategories = []Category{
	{ID: "programming", Name: "Programming"},
	{ID: "web-development", Name: "Web Development"},
	{ID: "data-science", Name: "Data Science"},
	{ID: "business", Name: "Business"},
	{ID: "design", Name: "Design"},
	{ID: "security", Name: "Security"},
	{ID: "mobile", Name: "Mobile"},
	{ID: "devops", Name: "DevOps"},
	{ID: "fiction", Name: "Fiction"},
	{ID: "mathematics", Name: "Mathematics"},
}
