package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPersonJSON(t *testing.T) {
	jsonInput := `{"id":"123","name":"John Doe","birthDate":"2023-06-10T00:00:00.000Z","isHidden":false,"isFavorite":true}`

	var p Person
	if err := json.Unmarshal([]byte(jsonInput), &p); err != nil {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}

	if p.BirthDate == nil {
		t.Fatalf("expected non-nil BirthDate")
	}

	if *p.BirthDate != "2023-06-10T00:00:00.000Z" {
		t.Errorf("expected '2023-06-10T00:00:00.000Z', got %q", *p.BirthDate)
	}
}

func TestUpdatePersonRequestJSON(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	req := UpdatePersonRequest{
		Name:      "John Doe",
		BirthDate: strPtr("1988-05-16"),
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}

	expected := `{"name":"John Doe","birthDate":"1988-05-16"}`
	if string(data) != expected {
		t.Errorf("expected %s, got %s", expected, string(data))
	}
}

func TestPeopleClientHTTPMethods(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			if r.URL.Path == "/people" {
				w.Write([]byte(`{"people":[{"id":"p-1","name":"Person 1"}]}`))
				return
			}
			if r.URL.Path == "/people/p-1" {
				w.Write([]byte(`{"id":"p-1","name":"Person 1"}`))
				return
			}
		case "POST":
			w.Write([]byte(`{"id":"p-2","name":"Person 2"}`))
			return
		case "PUT":
			w.Write([]byte(`{"id":"p-2","name":"Updated Person"}`))
			return
		case "DELETE":
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	c := NewClient(server.URL, "token")

	people, err := c.GetPeople(context.Background(), true)
	if err != nil || len(people) != 1 {
		t.Fatalf("GetPeople failed: %v", err)
	}

	person, err := c.GetPerson(context.Background(), "p-1")
	if err != nil || person.Name != "Person 1" {
		t.Fatalf("GetPerson failed: %v", err)
	}

	created, err := c.CreatePerson(context.Background(), CreatePersonRequest{Name: "Person 2"})
	if err != nil || created.ID != "p-2" {
		t.Fatalf("CreatePerson failed: %v", err)
	}

	updated, err := c.UpdatePerson(context.Background(), "p-2", UpdatePersonRequest{Name: "Updated Person"})
	if err != nil || updated.Name != "Updated Person" {
		t.Fatalf("UpdatePerson failed: %v", err)
	}

	err = c.DeletePerson(context.Background(), "p-2")
	if err != nil {
		t.Fatalf("DeletePerson failed: %v", err)
	}
}

func TestUpdatePersonRequestV4BirthDate(t *testing.T) {
	empty := ""
	full := "1988-05-16T00:00:00.000Z"
	cases := []struct {
		name string
		req  UpdatePersonRequest
		want string
	}{
		{"clear with empty string", UpdatePersonRequest{BirthDate: &empty}, `{"birthDate":null}`},
		{"clear flag", UpdatePersonRequest{ClearBirthDate: true}, `{"birthDate":null}`},
		{"datetime normalized", UpdatePersonRequest{BirthDate: &full}, `{"birthDate":"1988-05-16"}`},
	}
	for _, tc := range cases {
		b, err := json.Marshal(tc.req)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != tc.want {
			t.Errorf("%s: expected %s, got %s", tc.name, tc.want, b)
		}
	}

	b, _ := json.Marshal(CreatePersonRequest{Name: "A", BirthDate: &full})
	if string(b) != `{"name":"A","birthDate":"1988-05-16"}` {
		t.Errorf("unexpected create body %s", b)
	}
}
