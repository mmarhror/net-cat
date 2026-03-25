package server

import (
	"strings"
	"unicode"
)

func (s *Server) ValidName(user *User, name string) bool {
	if name == "" {
		user.Conn.Write([]byte("Choose a name...\n"))
		return false
	}
	s.Mut.Lock()
	defer s.Mut.Unlock()
	if len(name) >= 12 {
		user.Conn.Write([]byte("Name too long...\nMax 12 Characters\n"))
		return false
	}
	for _, usr := range s.Users {
		if strings.EqualFold(usr.Name, name) {
			user.Conn.Write([]byte("Name Taken, Try Another\n"))
			return false
		}
	}
	return ValidMsg(name)
}

func ValidMsg(msg string) bool {
	for _, char := range msg {
		if !unicode.IsPrint(char) {
			return false
		}
	}
	return !strings.HasPrefix(msg, "^[")
}
