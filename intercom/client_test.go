package intercom

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListAdmins(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/admins" {
			t.Errorf("Expected path /admins, got %s", r.URL.Path)
		}
		resp := AdminList{
			Admins: []Admin{{ID: "1", Email: "admin@example.com"}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	admins, err := client.ListAdmins()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(admins) != 1 {
		t.Errorf("Expected 1 admin, got %d", len(admins))
	}
}

func TestGetMe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me" {
			t.Errorf("Expected path /me, got %s", r.URL.Path)
		}
		resp := Admin{ID: "1", Name: "Me"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	me, err := client.GetMe()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if me.Name != "Me" {
		t.Errorf("Expected name Me, got %s", me.Name)
	}
}

func TestListTags(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tags" {
			t.Errorf("Expected path /tags, got %s", r.URL.Path)
		}
		resp := TagList{Tags: []Tag{{ID: "1", Name: "tag"}}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	tags, err := client.ListTags()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(tags) != 1 {
		t.Errorf("Expected 1 tag, got %d", len(tags))
	}
}

func TestCreateTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tags" {
			t.Errorf("Expected path /tags, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		resp := Tag{ID: "1", Name: "newtag"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	tag, err := client.CreateTag("newtag")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if tag.Name != "newtag" {
		t.Errorf("Expected name newtag, got %s", tag.Name)
	}
}

func TestSearchContacts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contacts/search" {
			t.Errorf("Expected path /contacts/search, got %s", r.URL.Path)
		}
		resp := ContactList{Contacts: []Contact{{ID: "1", Email: "test@example.com"}}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	contacts, err := client.SearchContacts(SearchQuery{Field: "email", Value: "test@example.com"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(contacts) != 1 {
		t.Errorf("Expected 1 contact, got %d", len(contacts))
	}
}

func TestListContacts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contacts" {
			t.Errorf("Expected path /contacts, got %s", r.URL.Path)
		}
		resp := ContactList{Contacts: []Contact{{ID: "1"}}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	list, err := client.ListContacts("")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(list.Contacts) != 1 {
		t.Errorf("Expected 1 contact, got %d", len(list.Contacts))
	}
}

func TestSearchConversations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations/search" {
			t.Errorf("Expected path /conversations/search, got %s", r.URL.Path)
		}
		resp := ConversationList{Conversations: []Conversation{{ID: "1"}}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	convos, err := client.SearchConversations(SearchQuery{Field: "field", Value: "val"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(convos) != 1 {
		t.Errorf("Expected 1 conversation, got %d", len(convos))
	}
}

func TestGetConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations/1" {
			t.Errorf("Expected path /conversations/1, got %s", r.URL.Path)
		}
		resp := Conversation{ID: "1"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	convo, err := client.GetConversation("1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if convo.ID != "1" {
		t.Errorf("Expected ID 1, got %s", convo.ID)
	}
}

func TestCreateConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations" {
			t.Errorf("Expected path /conversations, got %s", r.URL.Path)
		}
		resp := CreateConversationResponse{ConversationID: "1"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	resp, err := client.CreateConversation(CreateConversationRequest{Body: "hi"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if resp.ConversationID != "1" {
		t.Errorf("Expected ID 1, got %s", resp.ConversationID)
	}
}

func TestReplyConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations/1/reply" {
			t.Errorf("Expected path /conversations/1/reply, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	err := client.ReplyConversation("1", ReplyRequest{Body: "reply"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestCloseConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations/1/parts" {
			t.Errorf("Expected path /conversations/1/parts, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	err := client.CloseConversation("1", "admin1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestTagConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations/1/tags" {
			t.Errorf("Expected path /conversations/1/tags, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("token")
	client.BaseURL = server.URL

	err := client.TagConversation("1", "tag1", "admin1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
