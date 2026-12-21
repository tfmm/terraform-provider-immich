package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Person struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	BirthDate     *string `json:"birthDate,omitempty"`
	ThumbnailPath string  `json:"thumbnailPath,omitempty"`
	IsHidden      bool    `json:"isHidden"`
	IsFavorite    bool    `json:"isFavorite"`
}

type CreatePersonRequest struct {
	Name       string  `json:"name"`
	BirthDate  *string `json:"birthDate,omitempty"`
	IsHidden   bool    `json:"isHidden,omitempty"`
	IsFavorite bool    `json:"isFavorite,omitempty"`
}

type UpdatePersonRequest struct {
	Name      string  `json:"name,omitempty"`
	BirthDate *string `json:"birthDate,omitempty"`
	// ClearBirthDate sends an explicit null birthDate to remove it. Immich v4
	// validates birth dates strictly and rejects the empty string.
	ClearBirthDate bool  `json:"-"`
	IsHidden       *bool `json:"isHidden,omitempty"`
	IsFavorite     *bool `json:"isFavorite,omitempty"`
}

// NormalizeBirthDate converts a birth date to the strict YYYY-MM-DD form
// required by Immich v4. Values that cannot be parsed are returned unchanged
// so the server can report the error.
func NormalizeBirthDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return s
}

func (r UpdatePersonRequest) MarshalJSON() ([]byte, error) {
	out := struct {
		Name       string          `json:"name,omitempty"`
		BirthDate  json.RawMessage `json:"birthDate,omitempty"`
		IsHidden   *bool           `json:"isHidden,omitempty"`
		IsFavorite *bool           `json:"isFavorite,omitempty"`
	}{Name: r.Name, IsHidden: r.IsHidden, IsFavorite: r.IsFavorite}

	switch {
	case r.ClearBirthDate || (r.BirthDate != nil && strings.TrimSpace(*r.BirthDate) == ""):
		out.BirthDate = json.RawMessage("null")
	case r.BirthDate != nil:
		b, err := json.Marshal(NormalizeBirthDate(*r.BirthDate))
		if err != nil {
			return nil, err
		}
		out.BirthDate = b
	}
	return json.Marshal(out)
}

func (r CreatePersonRequest) MarshalJSON() ([]byte, error) {
	type alias CreatePersonRequest
	a := alias(r)
	if a.BirthDate != nil {
		if strings.TrimSpace(*a.BirthDate) == "" {
			a.BirthDate = nil
		} else {
			n := NormalizeBirthDate(*a.BirthDate)
			a.BirthDate = &n
		}
	}
	return json.Marshal(a)
}

func (c *Client) GetPeople(ctx context.Context, withHidden bool) ([]Person, error) {
	url := fmt.Sprintf("%s/people?withHidden=%v", c.HostURL, withHidden)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	// The API might return a paginated response or a simple array.
	// Based on docs, it returns an array of PersonResponseDto or a paginated response.
	// Actually, the docs say GET /people returns PeopleResponseDto which has people: PersonResponseDto[]
	// Let's check.
	var response struct {
		People []Person `json:"people"`
	}
	err = json.Unmarshal(body, &response)
	if err != nil {
		// Fallback to array if it's not wrapped
		var people []Person
		if err2 := json.Unmarshal(body, &people); err2 == nil {
			return people, nil
		}
		return nil, err
	}

	return response.People, nil
}

func (c *Client) GetPerson(ctx context.Context, id string) (*Person, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/people/%s", c.HostURL, id), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var person Person
	err = json.Unmarshal(body, &person)
	if err != nil {
		return nil, err
	}

	return &person, nil
}

func (c *Client) CreatePerson(ctx context.Context, person CreatePersonRequest) (*Person, error) {
	rb, err := json.Marshal(person)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/people", c.HostURL), bytes.NewBuffer(rb))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var newPerson Person
	err = json.Unmarshal(body, &newPerson)
	if err != nil {
		return nil, err
	}

	return &newPerson, nil
}

func (c *Client) UpdatePerson(ctx context.Context, id string, person UpdatePersonRequest) (*Person, error) {
	rb, err := json.Marshal(person)
	if err != nil {
		return nil, err
	}

	body, err := c.doUpdateRequest(ctx, fmt.Sprintf("%s/people/%s", c.HostURL, id), rb)
	if err != nil {
		return nil, err
	}

	var updatedPerson Person
	err = json.Unmarshal(body, &updatedPerson)
	if err != nil {
		return nil, err
	}

	return &updatedPerson, nil
}

func (c *Client) DeletePerson(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE", fmt.Sprintf("%s/people/%s", c.HostURL, id), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req)
	return err
}
