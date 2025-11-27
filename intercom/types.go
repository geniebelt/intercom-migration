package intercom

type Admin struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type AdminList struct {
	Type   string  `json:"type"`
	Admins []Admin `json:"admins"`
}

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type TagList struct {
	Type string `json:"type"`
	Tags []Tag  `json:"tags"`
}

type Contact struct {
	ID         string `json:"id"`
	ExternalID string `json:"external_id"`
	Email      string `json:"email"`
	Type       string `json:"type"`
	Name       string `json:"name"`
}

type ContactList struct {
	Type       string    `json:"type"`
	Contacts   []Contact `json:"data"` // /contacts returns "data"
	TotalCount int       `json:"total_count"`
	Pages      Pages     `json:"pages"`
}

type Pages struct {
	Type       string               `json:"type"`
	Next       *StartingAfterPaging `json:"next,omitempty"`
	Page       int                  `json:"page"`
	PerPage    int                  `json:"per_page"`
	TotalPages int                  `json:"total_pages"`
}

type StartingAfterPaging struct {
	PerPage       int    `json:"per_page"`
	StartingAfter string `json:"starting_after"`
}

type ConversationSource struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	Body   string `json:"body"`
	Subject string `json:"subject"`
	Author Author `json:"author"`
}

type Author struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ConversationPart struct {
	ID       string `json:"id"`
	PartType string `json:"part_type"`
	Body     string `json:"body"`
	Author   Author `json:"author"`
	Created  int64  `json:"created_at"`
}

type ConversationPartList struct {
	Type              string             `json:"type"`
	ConversationParts []ConversationPart `json:"conversation_parts"`
	TotalCount        int                `json:"total_count"`
}

type Conversation struct {
	ID                string               `json:"id"`
	Type              string               `json:"type"`
	Source            ConversationSource   `json:"source"`
	ConversationParts ConversationPartList `json:"conversation_parts"`
	CreatedAt         int64                `json:"created_at"`
	UpdatedAt         int64                `json:"updated_at"`
	State             string               `json:"state"`
}

type ConversationList struct {
	Type          string         `json:"type"`
	Conversations []Conversation `json:"conversations"`
	TotalCount    int            `json:"total_count"`
	Pages         Pages          `json:"pages"`
}

type SearchRequest struct {
	Query      *SearchQuery `json:"query,omitempty"`
	Pagination *Pagination  `json:"pagination,omitempty"`
}

type SearchQuery struct {
	Operator string        `json:"operator"`
	Value    interface{}   `json:"value"`
	Field    string        `json:"field,omitempty"`
}

type Pagination struct {
	PerPage       int    `json:"per_page,omitempty"`
	Page          int    `json:"page,omitempty"`
	StartingAfter string `json:"starting_after,omitempty"`
}

type CreateConversationRequest struct {
	From Author `json:"from"`
	Body string `json:"body"`
}

type CreateConversationResponse struct {
	ConversationID string `json:"conversation_id"` // Note: Create returns a simplified object with conversation_id
	ID             string `json:"id"`
}

type ReplyRequest struct {
	ID             string `json:"-"` // Path param
	Type           string `json:"type"` // "user" or "admin"
	MessageType    string `json:"message_type"` // "comment" or "note"
	Body           string `json:"body"`
	AdminID        string `json:"admin_id,omitempty"`
	IntercomUserID string `json:"intercom_user_id,omitempty"`
	Email          string `json:"email,omitempty"`
}

type ManageConversationRequest struct {
	ID          string `json:"-"`
	MessageType string `json:"message_type"` // "close"
	AdminID     string `json:"admin_id"`
}

type TagConversationRequest struct {
	ID      string `json:"-"`
	TagID   string `json:"id"` // The tag ID
	AdminID string `json:"admin_id"`
}

type CreateTagRequest struct {
	Name string `json:"name"`
}
