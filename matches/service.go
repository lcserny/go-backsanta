package matches

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"

	"go-backsanta/api"

	"github.com/google/uuid"
)

type Service struct {
	mu      sync.RWMutex
	matches map[string]string
}

func NewService() *Service {
	return &Service{
		matches: make(map[string]string),
	}
}

func (s *Service) GenerateMatches(names map[string][]string) ([]NameTokenPair, error) {
	if err := s.validateExclusions(names); err != nil {
		return nil, err
	}

	s.mu.Lock()
	clear(s.matches)
	s.mu.Unlock()

	var pairs []NameTokenPair
	for i := 0; i < 10; i++ {
		pairs = s.generateMatchesInternal(names)
		if len(pairs) == len(names) {
			break
		}
	}

	if len(pairs) != len(names) {
		return nil, &api.ClientError{Message: "Could not generate correct matches from input given"}
	}

	return pairs, nil
}

func (s *Service) FindTarget(token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	target, ok := s.matches[token]
	if !ok {
		return "", &api.ClientError{Message: fmt.Sprintf("No match found for token %s", token)}
	}

	delete(s.matches, token)
	return target, nil
}

func (s *Service) ClearGeneratedMatches() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matches = make(map[string]string)
}

func (s *Service) generateMatchesInternal(names map[string][]string) []NameTokenPair {
	s.mu.Lock()
	defer s.mu.Unlock()

	namesTaken := make(map[string]bool)
	var pairs []NameTokenPair

	for name, excludes := range names {
		drawPool := make([]string, 0)
		for n := range names {
			if n == name {
				continue
			}
			if contains(excludes, n) {
				continue
			}
			if namesTaken[n] {
				continue
			}
			drawPool = append(drawPool, n)
		}

		if len(drawPool) == 0 {
			return nil
		}

		idx := rand.Intn(len(drawPool))
		target := drawPool[idx]
		namesTaken[target] = true

		token := uuid.New().String()
		s.matches[token] = target
		pairs = append(pairs, NameTokenPair{Name: name, Token: token})
	}

	return pairs
}

func (s *Service) validateExclusions(names map[string][]string) error {
	allNames := make([]string, 0, len(names))
	for n := range names {
		allNames = append(allNames, n)
	}
	sort.Strings(allNames)

	for name, excludes := range names {
		allExcludes := make([]string, 0, len(excludes)+1)
		allExcludes = append(allExcludes, excludes...)
		allExcludes = append(allExcludes, name)
		sort.Strings(allExcludes)

		if equalSlices(allNames, allExcludes) {
			return &api.ClientError{Message: fmt.Sprintf("Exclude list for %s contains all names", name)}
		}
	}

	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
