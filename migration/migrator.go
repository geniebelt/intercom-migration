package migration

import (
	"fmt"
	"intercom-migration/intercom"
	"strings"
	"time"
)

type Migrator struct {
	SourceClient *intercom.Client
	DestClient   *intercom.Client
	State        *State
	AdminMap     map[string]string
	DefaultAdmin *intercom.Admin
	MigrationTag *intercom.Tag
}

func NewMigrator(sourceToken, destToken string, state *State) *Migrator {
	return &Migrator{
		SourceClient: intercom.NewClient(sourceToken),
		DestClient:   intercom.NewClient(destToken),
		State:        state,
	}
}

func (m *Migrator) Initialize() error {
	// 1. Build Admin Map
	if err := m.buildAdminMap(); err != nil {
		return fmt.Errorf("failed to build admin map: %w", err)
	}

	// 2. Get Default Admin
	admin, err := m.DestClient.GetMe()
	if err != nil {
		return fmt.Errorf("failed to get default admin: %w", err)
	}
	m.DefaultAdmin = admin
	fmt.Printf("Default Admin: %s (%s)\n", m.DefaultAdmin.Name, m.DefaultAdmin.ID)

	// 3. Ensure Migration Tag
	tag, err := m.ensureMigrationTag()
	if err != nil {
		return fmt.Errorf("failed to ensure migration tag: %w", err)
	}
	m.MigrationTag = tag

	return nil
}

func (m *Migrator) buildAdminMap() error {
	fmt.Println("--- Building Admin Map ---")
	destAdmins, err := m.DestClient.ListAdmins()
	if err != nil {
		return err
	}

	destLookup := make(map[string]string)
	for _, admin := range destAdmins {
		localPart := strings.Split(strings.ToLower(strings.TrimSpace(admin.Email)), "@")[0]
		destLookup[localPart] = admin.ID
		fmt.Printf("  DEST ADMIN: %s -> ID: %s\n", admin.Email, admin.ID)
	}

	sourceAdmins, err := m.SourceClient.ListAdmins()
	if err != nil {
		return err
	}

	m.AdminMap = make(map[string]string)
	for _, sourceAdmin := range sourceAdmins {
		if sourceAdmin.Email == "" {
			continue
		}
		localPart := strings.Split(strings.ToLower(strings.TrimSpace(sourceAdmin.Email)), "@")[0]
		localShortPart := strings.Split(localPart, ".")[0]

		if destID, ok := destLookup[localPart]; ok {
			m.AdminMap[sourceAdmin.ID] = destID
			fmt.Printf("  MATCH: %s -> ID: %s\n", sourceAdmin.Email, destID)
		} else if destID, ok := destLookup[localShortPart]; ok {
			m.AdminMap[sourceAdmin.ID] = destID
			fmt.Printf("  MATCH (short): %s -> ID: %s\n", sourceAdmin.Email, destID)
		} else {
			fmt.Printf("  NO MATCH: %s (Will use fallback)\n", sourceAdmin.Email)
		}
	}
	return nil
}

func (m *Migrator) ensureMigrationTag() (*intercom.Tag, error) {
	tagName := "letsbuild-migration"
	tags, err := m.DestClient.ListTags()
	if err != nil {
		return nil, err
	}

	for _, tag := range tags {
		if strings.EqualFold(tag.Name, tagName) {
			fmt.Printf("Migration tag '%s' already exists (ID: %s)\n", tagName, tag.ID)
			return &tag, nil
		}
	}

	newTag, err := m.DestClient.CreateTag(tagName)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Created migration tag '%s' (ID: %s)\n", tagName, newTag.ID)
	return newTag, nil
}

func (m *Migrator) MigrateUser(email string) error {
	if email == "" {
		return fmt.Errorf("email is empty")
	}

	if m.State.IsUserMigrated(email) {
		fmt.Printf("  Skipping: User %s already has migrated conversations.\n", email)
		return nil
	}

	// Find user in source workspace
	// Ruby: source_client.contacts.search(query: { field: 'email', operator: '=', value: user_email })
	query := intercom.SearchQuery{
		Field:    "email",
		Operator: "=",
		Value:    email,
	}
	sourceContacts, err := m.SourceClient.SearchContacts(query)
	if err != nil {
		return fmt.Errorf("error searching source contact: %w", err)
	}
	if len(sourceContacts) == 0 {
		fmt.Printf("  Skipping: User %s not found in source workspace.\n", email)
		m.State.MarkUserMigrated(email)
		return nil
	}
	// sourceUser := sourceContacts[0] // Not strictly needed unless we need source ID, but we search conversations by email

	// Find user in destination workspace (needed for ID)
	destContacts, err := m.DestClient.SearchContacts(query)
	if err != nil {
		return fmt.Errorf("error searching dest contact: %w", err)
	}
	if len(destContacts) == 0 {
		fmt.Printf("  Skipping: User %s not found in destination workspace.\n", email)
		// Should we mark as migrated? Ruby script iterates destination users, so this case shouldn't happen if we drive by dest users.
		// But for `single` command, we might provide an email that doesn't exist in dest.
		return nil
	}
	destUser := destContacts[0]

	// Fetch conversations from source
	// Ruby query:
	// operator: 'AND', value: [ { field: 'source.author.email', operator: '=', value: user_email }, { field: 'source.author.type', operator: '!=', value: 'admin' } ]
	
	complexQuery := intercom.SearchQuery{
		Operator: "AND",
		Value: []intercom.SearchQuery{
			{Field: "source.author.email", Operator: "=", Value: email},
			{Field: "source.author.type", Operator: "!=", Value: "admin"},
		},
	}

	sourceConversations, err := m.SourceClient.SearchConversations(complexQuery)
	if err != nil {
		return fmt.Errorf("error fetching conversations: %w", err)
	}

	if len(sourceConversations) == 0 {
		fmt.Printf("  No conversations found for %s in source workspace.\n", email)
		m.State.MarkUserMigrated(email)
		return nil
	}

	fmt.Printf("  Found %d conversation(s) for %s\n", len(sourceConversations), email)

	// For single user migration, we might want to parallelize this loop.
	// But for now, let's keep it sequential here and allow caller to use MigrateConversation if they want fine-grained control.
	// Actually, to support the "single" command requirement of parallel workers, I should expose a way to migrate a list of conversations.
	
	return m.MigrateConversations(sourceConversations, destUser, email)
}

func (m *Migrator) MigrateConversations(conversations []intercom.Conversation, destUser intercom.Contact, userEmail string) error {
	for i, convoSummary := range conversations {
		if m.State.IsConversationMigrated(convoSummary.ID) {
			fmt.Printf("  [%d/%d] Skipping conversation: %s (already migrated)\n", i+1, len(conversations), convoSummary.ID)
			continue
		}

		if err := m.MigrateConversation(convoSummary.ID, destUser, userEmail); err != nil {
			fmt.Printf("    Error migrating conversation %s: %v\n", convoSummary.ID, err)
			continue
		}
	}
	m.State.MarkUserMigrated(userEmail)
	fmt.Printf("  Completed migration for %s\n", userEmail)
	return nil
}

func (m *Migrator) MigrateConversation(conversationID string, destUser intercom.Contact, userEmail string) error {
	// Fetch full conversation
	fullConvo, err := m.SourceClient.GetConversation(conversationID)
	if err != nil {
		return fmt.Errorf("error fetching conversation: %w", err)
	}

	fmt.Printf("    Processing conversation: %s...\n", fullConvo.ID)

	// Create new conversation
	createReq := intercom.CreateConversationRequest{
		From: intercom.Author{Type: "user", ID: destUser.ID},
		Body: fullConvo.Source.Body,
	}
	newConvoResp, err := m.DestClient.CreateConversation(createReq)
	if err != nil {
		return fmt.Errorf("error creating conversation: %w", err)
	}
	fmt.Printf("    -> Created new conversation %s\n", newConvoResp.ConversationID)

	// Wait for conversation to be available (Retry logic)
	var newConvo *intercom.Conversation
	for retries := 0; retries < 5; retries++ {
		newConvo, err = m.DestClient.GetConversation(newConvoResp.ConversationID)
		if err == nil {
			break
		}
		time.Sleep(time.Duration(1+(retries%2)) * time.Second)
	}
	if err != nil {
		return fmt.Errorf("error fetching newly created conversation %s: %w", newConvoResp.ConversationID, err)
	}

	// Tag conversation
	if err := m.DestClient.TagConversation(newConvo.ID, m.MigrationTag.ID, m.DefaultAdmin.ID); err != nil {
		fmt.Printf("    Error tagging conversation: %v\n", err)
	} else {
		fmt.Println("    -> Tagged conversation with migration tag.")
	}

	// Replay parts
	for _, part := range fullConvo.ConversationParts.ConversationParts {
		if part.Body == "" {
			continue
		}

		if part.Author.Type == "admin" {
			targetAdminID := m.DefaultAdmin.ID
			if mappedID, ok := m.AdminMap[part.Author.ID]; ok {
				targetAdminID = mappedID
			}

			replyReq := intercom.ReplyRequest{
				Type:        "admin",
				MessageType: "note",
				AdminID:     targetAdminID,
				Body:        "(Migrated) " + part.Body,
			}
			if err := m.DestClient.ReplyConversation(newConvo.ID, replyReq); err != nil {
				fmt.Printf("      Error adding admin reply: %v\n", err)
			}
		} else {
			replyReq := intercom.ReplyRequest{
				Type:           "user",
				MessageType:    "comment",
				IntercomUserID: destUser.ID,
				Email:          userEmail,
				Body:           "(Migrated) " + part.Body,
			}
			if err := m.DestClient.ReplyConversation(newConvo.ID, replyReq); err != nil {
				fmt.Printf("      Error adding user reply: %v\n", err)
			}
		}
		time.Sleep(500 * time.Millisecond) // Rate limit respect
	}

	// Close conversation
	if err := m.DestClient.CloseConversation(newConvo.ID, m.DefaultAdmin.ID); err != nil {
		fmt.Printf("    Error closing conversation: %v\n", err)
	} else {
		fmt.Println("    -> Conversation migrated and closed.")
	}

	m.State.MarkConversationMigrated(fullConvo.ID)
	return nil
}
