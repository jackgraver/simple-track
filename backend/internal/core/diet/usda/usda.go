// Package usda searches USDA FoodData Central for generic foods and their macros
// (https://fdc.nal.usda.gov/api-guide). The data is public domain; the API needs a free key.
package usda

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"be-simpletracker/internal/upstream"

	"golang.org/x/time/rate"
)

const (
	DefaultURL = "https://api.nal.usda.gov/fdc/v1"
	maxResults = 10
	// Shorter queries match half the database.
	minQuery = 2
	maxQuery = 100
)

// Nutrient ids. Some have several, by dataset and method; the first one present is used.
var (
	energy  = []int{1008, 2048, 2047} // label value, Atwater specific factors, Atwater general factors
	protein = []int{1003}
	fat     = []int{1004, 1085}
	carbs   = []int{1005, 1050}
	fiber   = []int{1079, 2033}
	sugar   = []int{2000, 1063}
)

// Food is a match with its macros per serving, named like the fields of diet.Food.
type Food struct {
	FdcID         int     `json:"fdc_id"`
	Name          string  `json:"name"`
	ServingType   string  `json:"serving_type"`
	ServingAmount float64 `json:"serving_amount"`
	Calories      float64 `json:"calories"`
	Protein       float64 `json:"protein"`
	Fat           float64 `json:"fat"`
	Carbs         float64 `json:"carbs"`
	Fiber         float64 `json:"fiber"`
	Sugar         float64 `json:"sugar"`
}

type Service struct {
	api      *upstream.Client
	key      string
	searches *upstream.Cache[[]Food]
}

func NewService(baseURL, key string) *Service {
	key = strings.TrimSpace(key)
	return &Service{
		key: key,
		api: upstream.New(upstream.Config{
			Name: "USDA", BaseURL: baseURL,
			Auth: func(req *http.Request) { req.Header.Set("X-Api-Key", key) },
			// 1000 an hour; going over blocks the key for an hour.
			Rate: rate.Every(4 * time.Second), Burst: 50,
		}),
		searches: upstream.NewCache[[]Food](upstream.CacheConfig{
			Max: 1000, TTL: 24 * time.Hour, StaleFor: 30 * 24 * time.Hour, FetchTimeout: 15 * time.Second,
		}),
	}
}

// Reset forgets cached answers, failures and throttling.
func (s *Service) Reset() {
	s.searches.Reset()
	s.api.Reset()
}

type searchRequest struct {
	Query           string   `json:"query"`
	DataType        []string `json:"dataType"`
	PageSize        int      `json:"pageSize"`
	RequireAllWords bool     `json:"requireAllWords"`
}

type searchResponse struct {
	Foods []struct {
		FdcID         int        `json:"fdcId"`
		Description   string     `json:"description"`
		FoodNutrients []nutrient `json:"foodNutrients"`
	} `json:"foods"`
}

type nutrient struct {
	ID    int     `json:"nutrientId"`
	Value float64 `json:"value"`
}

// Search returns generic foods (the Foundation and SR Legacy datasets, no brands) matching every
// word of query, best first. A query that is too short has no results.
func (s *Service) Search(ctx context.Context, query string) ([]Food, error) {
	query = strings.ToLower(strings.Join(strings.Fields(query), " "))
	if runes := []rune(query); len(runes) < minQuery {
		return []Food{}, nil
	} else if len(runes) > maxQuery {
		query = string(runes[:maxQuery])
	}
	if s.key == "" {
		return nil, upstream.Errorf(upstream.ErrNotConfigured, "set USDA_API_KEY to search USDA foods")
	}
	foods, err := s.searches.Do(ctx, query, func(ctx context.Context) ([]Food, error) {
		var resp searchResponse
		err := s.api.Post(ctx, "/foods/search", searchRequest{
			Query: query, DataType: []string{"Foundation", "SR Legacy"}, PageSize: maxResults, RequireAllWords: true,
		}, &resp)
		if err != nil {
			return nil, err
		}
		foods := make([]Food, 0, len(resp.Foods))
		for _, f := range resp.Foods {
			n := f.FoodNutrients
			foods = append(foods, Food{
				FdcID: f.FdcID, Name: strings.TrimSpace(f.Description),
				ServingType: "g", ServingAmount: 100, // both datasets are per 100 g
				Calories: amount(n, energy), Protein: amount(n, protein), Fat: amount(n, fat),
				Carbs: amount(n, carbs), Fiber: amount(n, fiber), Sugar: amount(n, sugar),
			})
		}
		return foods, nil
	})
	if err != nil {
		return nil, err
	}
	return slices.Clone(foods), nil // the cached slice is shared
}

// amount returns the first of ids that the food reports, or 0. Carbs are computed by difference
// upstream and can come out slightly negative.
func amount(nutrients []nutrient, ids []int) float64 {
	for _, id := range ids {
		if i := slices.IndexFunc(nutrients, func(n nutrient) bool { return n.ID == id }); i >= 0 {
			return max(nutrients[i].Value, 0)
		}
	}
	return 0
}
