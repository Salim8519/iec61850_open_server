package service

import "studio-engine/internal/pyjson"

// Terminal returns the stored Terminal sessions section (ADR-0154), or nil when the project
// has none.
func (s *Service) Terminal() *pyjson.Object {
	value, _ := s.Project().Get("terminal")
	section, _ := value.(*pyjson.Object)
	return section
}

// UpdateTerminal runs change on the current section under the mutation lock and stores the
// result as a normal project change: saved, undoable while the IEDs are stopped ("Terminal
// session change"), and announced. On an error nothing changes.
func (s *Service) UpdateTerminal(change func(section *pyjson.Object) (*pyjson.Object, error)) error {
	s.mutate.Lock()
	defer s.mutate.Unlock()
	value, _ := s.current.Load().project.Get("terminal")
	section, _ := value.(*pyjson.Object)
	next, err := change(section)
	if err != nil {
		return err
	}
	return s.replace("terminal", next, "terminal")
}
