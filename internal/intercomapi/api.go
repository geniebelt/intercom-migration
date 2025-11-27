package intercomapi

import (
	"encoding/json"
	"fmt"
	"log"

	"gopkg.in/intercom/intercom-go.v2"
)

func FindContactByEmail(client *intercom.Client, email string) ([]intercom.Contact, error) {
	url := "contacts/search"
	reqBody := SearchRequest{
		Query: SearchQuery{
			Field:    "email",
			Operator: "=",
			Value:    email,
		},
	}
	
	respBytes, err := client.HTTPClient.Post(url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to search contacts: %w", err)
	}

	var list CustomContactList
	if err := json.Unmarshal(respBytes, &list); err != nil {
		return nil, fmt.Errorf("failed to unmarshal search response: %w", err)
	}

	return list.Data, nil
}

func FetchAllContacts(client *intercom.Client, out chan<- intercom.Contact) {
	url := "/contacts"
	queryParams := &ContactQueryParams{
		PerPage: 100,
	}

	for {
		log.Printf("Fetching contacts (StartingAfter: %s)...", queryParams.StartingAfter)
		
		respBytes, err := client.HTTPClient.Get(url, queryParams)
		if err != nil {
			log.Printf("Error fetching contacts: %v", err)
			break
		}

		var list CustomContactList
		if err := json.Unmarshal(respBytes, &list); err != nil {
			log.Printf("Error unmarshalling contacts: %v", err)
			break
		}

		log.Printf("Fetched %d contacts. Total pages: %d", len(list.Data), list.Pages.TotalPages)

		for _, contact := range list.Data {
			out <- contact
		}

		if list.Pages.Next == nil || list.Pages.Next.StartingAfter == "" {
			break
		}
		
		queryParams.StartingAfter = list.Pages.Next.StartingAfter
	}
}
