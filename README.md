# Intercom Migration Tool

This tool helps migrate Intercom conversations and contacts from a source workspace to a destination workspace. It is designed to replace legacy Ruby scripts with a more performant Go implementation. It will recreate conversations for existing users/contacts in destination workspace. It tags conversation with "migrated" tag.
Replays to the chat are added as notes in order not to trigger notifications for users.

## Prerequisites

- Go 1.21 or higher
- Intercom Access Tokens for both Source and Destination workspaces.

## Building the Project

To build the binary, run the following command in the project root:

```bash
go build -o migrate main.go
```

This will create an executable named `migrate`.

## Configuration

The tool requires two Intercom access tokens. You can provide them either via command-line flags or environment variables.

### Environment Variables (Recommended)

```bash
export INTERCOM_SOURCE_TOKEN="your_source_token"
export INTERCOM_DEST_TOKEN="your_destination_token"
```

### Command Line Flags

You can also pass tokens directly to the commands using `-source_token` and `-dest_token`.

## Usage

The tool supports three main commands: `check`, `single`, and `all`.

### 1. Check a User

Checks if a user exists in both the source and destination workspaces and counts their conversations.

```bash
./migrate check -email user@example.com
```

### 2. Migrate a Single User

Migrates a specific user and their conversations from source to destination.

```bash
./migrate single -email user@example.com
```

### 3. Migrate All Users

Iterates through all users in the destination workspace (who have been imported via CSV) and migrates their conversations from the source workspace.

```bash
./migrate all
```

This command uses a worker pool to process users in parallel for better performance.

## State Management

The tool tracks progress to avoid re-migrating data:

- `migrated_conversations.txt`: Stores IDs of migrated conversations.
- `migrated_users.txt`: Stores emails of fully migrated users.

If you need to re-run a migration for a user or conversation, you may need to remove the corresponding entries from these files.
