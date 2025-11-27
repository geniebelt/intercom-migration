package intercom

import "fmt"

func (c *Client) SearchContacts(query SearchQuery) ([]Contact, error) {
	// Search API uses pagination. We might need to fetch all pages if we want "first" or "all".
	// The Ruby script uses `source_contacts.first` so maybe we just need the first page.
	// But for correctness, search might return multiple pages.
	// However, the script searches by email, which should be unique-ish.
	
	req := SearchRequest{
		Query: &query,
		Pagination: &Pagination{
			PerPage: 150, // Max page size
		},
	}

	var result ContactList
	err := c.Post("/contacts/search", req, &result)
	if err != nil {
		return nil, err
	}
	return result.Contacts, nil
}

// ListContacts fetches a single page of contacts
func (c *Client) ListContacts(page int) (*ContactList, error) {
	// Note: Intercom API for /contacts might use cursor or page.
	// If it uses page param:
	query := map[string]string{
		"per_page": "150",
		"page":     fmt.Sprintf("%d", page),
	}
	
	var result ContactList
	err := c.Get("/contacts", query, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
