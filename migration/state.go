package migration

import (
	"bufio"
	"os"
	"sync"
)

type State struct {
	mu                    sync.Mutex
	MigratedConversations map[string]bool
	MigratedUsers         map[string]bool
	ConvFile              string
	UserFile              string
}

func NewState(convFile, userFile string) (*State, error) {
	s := &State{
		MigratedConversations: make(map[string]bool),
		MigratedUsers:         make(map[string]bool),
		ConvFile:              convFile,
		UserFile:              userFile,
	}

	if err := s.load(convFile, s.MigratedConversations); err != nil {
		return nil, err
	}
	if err := s.load(userFile, s.MigratedUsers); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *State) load(filename string, target map[string]bool) error {
	file, err := os.Open(filename)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		target[scanner.Text()] = true
	}
	return scanner.Err()
}

func (s *State) IsConversationMigrated(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.MigratedConversations[id]
}

func (s *State) IsUserMigrated(email string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.MigratedUsers[email]
}

func (s *State) MarkConversationMigrated(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.MigratedConversations[id] {
		return nil
	}

	f, err := os.OpenFile(s.ConvFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.WriteString(id + "\n"); err != nil {
		return err
	}

	s.MigratedConversations[id] = true
	return nil
}

func (s *State) MarkUserMigrated(email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.MigratedUsers[email] {
		return nil
	}

	f, err := os.OpenFile(s.UserFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.WriteString(email + "\n"); err != nil {
		return err
	}

	s.MigratedUsers[email] = true
	return nil
}
