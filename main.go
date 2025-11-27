package main

import (
	"flag"
	"fmt"
	"intercom-migration/intercom"
	"intercom-migration/migration"
	"log"
	"os"
	"runtime"
	"sync"
)

func main() {
	checkCmd := flag.NewFlagSet("check", flag.ExitOnError)
	checkEmail := checkCmd.String("email", "", "Email of the user to check")

	singleCmd := flag.NewFlagSet("single", flag.ExitOnError)
	singleEmail := singleCmd.String("email", "", "Email of the user to migrate")

	allCmd := flag.NewFlagSet("all", flag.ExitOnError)

	// Global flags (need to be parsed manually or passed as args)
	// The user requirement says "always accepts to named paramters for intercom tokens".
	// I'll assume they are passed as flags to the main command, but Go's flag package is tricky with subcommands.
	// I'll define them on each FlagSet or parse them before subcommands.
	// Let's parse them before subcommands.
	
	sourceToken := flag.String("source_token", "", "Source Intercom Token")
	destToken := flag.String("dest_token", "", "Destination Intercom Token")
	
	// We need to handle the case where flags are passed after subcommand too?
	// Standard Go flags: `tool -token=... subcommand ...`
	// User example: `./migrate check -email=...`
	// It doesn't show tokens in the example command, implying they might be env vars or passed before.
	// "always accepts to named paramters for intercom tokens"
	// I'll add them to all flagsets to be safe, or just use env vars as fallback.
	// Let's add them to all flagsets.

	checkCmd.StringVar(sourceToken, "source_token", "", "Source Intercom Token")
	checkCmd.StringVar(destToken, "dest_token", "", "Destination Intercom Token")
	
	singleCmd.StringVar(sourceToken, "source_token", "", "Source Intercom Token")
	singleCmd.StringVar(destToken, "dest_token", "", "Destination Intercom Token")

	allCmd.StringVar(sourceToken, "source_token", "", "Source Intercom Token")
	allCmd.StringVar(destToken, "dest_token", "", "Destination Intercom Token")

	if len(os.Args) < 2 {
		fmt.Println("expected 'check', 'single' or 'all' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		checkCmd.Parse(os.Args[2:])
	case "single":
		singleCmd.Parse(os.Args[2:])
	case "all":
		allCmd.Parse(os.Args[2:])
	default:
		fmt.Println("expected 'check', 'single' or 'all' subcommands")
		os.Exit(1)
	}

	if *sourceToken == "" {
		*sourceToken = os.Getenv("INTERCOM_SOURCE_TOKEN")
	}
	if *destToken == "" {
		*destToken = os.Getenv("INTERCOM_DEST_TOKEN")
	}

	if *sourceToken == "" || *destToken == "" {
		fmt.Println("Source and Destination tokens are required (via flags or env vars)")
		os.Exit(1)
	}

	state, err := migration.NewState("migrated_conversations.txt", "migrated_users.txt")
	if err != nil {
		log.Fatalf("Failed to load state: %v", err)
	}

	migrator := migration.NewMigrator(*sourceToken, *destToken, state)
	if err := migrator.Initialize(); err != nil {
		log.Fatalf("Failed to initialize migrator: %v", err)
	}

	switch os.Args[1] {
	case "check":
		if *checkEmail == "" {
			fmt.Println("Email is required for check command")
			os.Exit(1)
		}
		runCheck(migrator, *checkEmail)
	case "single":
		if *singleEmail == "" {
			fmt.Println("Email is required for single command")
			os.Exit(1)
		}
		runSingle(migrator, *singleEmail)
	case "all":
		runAll(migrator)
	}
}

func runCheck(m *migration.Migrator, email string) {
	fmt.Printf("Checking user: %s\n", email)

	// Check Source
	query := intercom.SearchQuery{Field: "email", Operator: "=", Value: email}
	sourceContacts, err := m.SourceClient.SearchContacts(query)
	if err != nil {
		fmt.Printf("Error searching source: %v\n", err)
		return
	}
	
	sourceCount := 0
	if len(sourceContacts) > 0 {
		fmt.Printf("Found in Source: Yes (ID: %s)\n", sourceContacts[0].ID)
		
		// Count conversations
		complexQuery := intercom.SearchQuery{
			Operator: "AND",
			Value: []intercom.SearchQuery{
				{Field: "source.author.email", Operator: "=", Value: email},
				{Field: "source.author.type", Operator: "!=", Value: "admin"},
			},
		}
		convos, err := m.SourceClient.SearchConversations(complexQuery)
		if err != nil {
			fmt.Printf("Error counting source conversations: %v\n", err)
		} else {
			sourceCount = len(convos)
			fmt.Printf("Source Conversations: %d\n", sourceCount)
		}
	} else {
		fmt.Println("Found in Source: No")
	}

	// Check Destination
	destContacts, err := m.DestClient.SearchContacts(query)
	if err != nil {
		fmt.Printf("Error searching destination: %v\n", err)
		return
	}

	if len(destContacts) > 0 {
		fmt.Printf("Found in Destination: Yes (ID: %s)\n", destContacts[0].ID)
	} else {
		fmt.Println("Found in Destination: No")
	}
}

func runSingle(m *migration.Migrator, email string) {
	fmt.Printf("Migrating single user: %s\n", email)
	
	// 1. Find user in dest
	query := intercom.SearchQuery{Field: "email", Operator: "=", Value: email}
	destContacts, err := m.DestClient.SearchContacts(query)
	if err != nil || len(destContacts) == 0 {
		fmt.Printf("User not found in destination or error: %v\n", err)
		return
	}
	destUser := destContacts[0]

	// 2. Fetch conversations from source
	complexQuery := intercom.SearchQuery{
		Operator: "AND",
		Value: []intercom.SearchQuery{
			{Field: "source.author.email", Operator: "=", Value: email},
			{Field: "source.author.type", Operator: "!=", Value: "admin"},
		},
	}
	sourceConversations, err := m.SourceClient.SearchConversations(complexQuery)
	if err != nil {
		fmt.Printf("Error fetching source conversations: %v\n", err)
		return
	}

	if len(sourceConversations) == 0 {
		fmt.Println("No conversations to migrate.")
		m.State.MarkUserMigrated(email)
		return
	}

	// 3. Parallel Migration
	workerCount := runtime.NumCPU() * 2
	fmt.Printf("Starting %d workers for %d conversations...\n", workerCount, len(sourceConversations))

	jobs := make(chan intercom.Conversation, len(sourceConversations))
	var wg sync.WaitGroup

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for convo := range jobs {
				if m.State.IsConversationMigrated(convo.ID) {
					fmt.Printf("Skipping %s (migrated)\n", convo.ID)
					continue
				}
				if err := m.MigrateConversation(convo.ID, destUser, email); err != nil {
					fmt.Printf("Error migrating %s: %v\n", convo.ID, err)
				}
			}
		}()
	}

	for _, convo := range sourceConversations {
		jobs <- convo
	}
	close(jobs)
	wg.Wait()

	m.State.MarkUserMigrated(email)
	fmt.Println("Migration finished.")
}

func runAll(m *migration.Migrator) {
	fmt.Println("Migrating all users from destination...")

	workerCount := runtime.NumCPU() * 4
	fmt.Printf("Starting %d workers...\n", workerCount)

	jobs := make(chan intercom.Contact, 100)
	var wg sync.WaitGroup

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for user := range jobs {
				if err := m.MigrateUser(user.Email); err != nil {
					fmt.Printf("Error migrating user %s: %v\n", user.Email, err)
				}
			}
		}()
	}

	// Iterate pages
	var startingAfter string
	page := 1
	for {
		fmt.Printf("Fetching page %d of users...\n", page)
		contactList, err := m.DestClient.ListContacts(startingAfter)
		if err != nil {
			fmt.Printf("Error fetching contacts page %d: %v\n", page, err)
			break
		}

		for _, contact := range contactList.Contacts {
			jobs <- contact
		}

		if contactList.Pages.Next == nil || contactList.Pages.Next.StartingAfter == "" {
			break
		}
		startingAfter = contactList.Pages.Next.StartingAfter
		page++
	}
	close(jobs)
	wg.Wait()
	fmt.Println("All users processed.")
}
