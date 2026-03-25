package helpers

func ValidName(s *Server, name string) string {
	if name == "" {
		return name
	}
	if len(name) > 12 {
		return "name length should be less than 13 characters\n"
	}
	s.Mu.Lock()
	for _, user := range s.Users {
		if user.Name == name {
			return "name taken, try another\n"
		}
	}
	s.Mu.Unlock()
	return "ok"
}
