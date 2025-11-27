package intercom

import "fmt"

func (c *Client) SearchConversations(query SearchQuery) ([]Conversation, error) {
	// We need to handle pagination to get ALL conversations for the user.
	// The Ruby script iterates `source_conversations.each_with_index`.
	// It implies it gets a list.
	// I'll implement fetching all pages here.

	var allConversations []Conversation
	page := 1
	totalPages := 1

	for page <= totalPages {
		req := SearchRequest{
			Query: &query,
			Pagination: &Pagination{
				PerPage: 150,
				Page:    page,
			},
		}

		var result ConversationList
		err := c.Post("/conversations/search", req, &result)
		if err != nil {
			return nil, err
		}

		allConversations = append(allConversations, result.Conversations...)
		
		if result.Pages.TotalPages > 0 {
			totalPages = result.Pages.TotalPages
		}
		if result.Pages.Next == "" || page >= totalPages {
			break
		}
		page++
	}

	return allConversations, nil
}

func (c *Client) GetConversation(id string) (*Conversation, error) {
	var convo Conversation
	err := c.Get("/conversations/"+id, nil, &convo)
	if err != nil {
		return nil, err
	}
	return &convo, nil
}

func (c *Client) CreateConversation(req CreateConversationRequest) (*CreateConversationResponse, error) {
	var resp CreateConversationResponse
	err := c.Post("/conversations", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ReplyConversation(conversationID string, req ReplyRequest) error {
	// The ID is in the path, not body
	return c.Post(fmt.Sprintf("/conversations/%s/reply", conversationID), req, nil)
}

func (c *Client) CloseConversation(conversationID string, adminID string) error {
	req := ManageConversationRequest{
		MessageType: "close",
		AdminID:     adminID,
	}
	return c.Post(fmt.Sprintf("/conversations/%s/parts", conversationID), req, nil)
}

func (c *Client) TagConversation(conversationID string, tagID string, adminID string) error {
	req := TagConversationRequest{
		TagID:   tagID,
		AdminID: adminID,
	}
	return c.Post(fmt.Sprintf("/conversations/%s/tags", conversationID), req, nil)
}
