package helpers

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

func (s *Server) MessageBroadcast() {
	for {
		s.Mu.Lock()
		for msg := range s.Channel {
			for _, user := range s.Users {
				user.Conn.Write([]byte(msg))
			}
		}
		s.Mu.Unlock()
	}
}

type User struct {
	Name string
	Conn net.Conn
}

type Server struct {
	Users   []*User
	Channel chan string
	Mu      sync.Mutex
}

func (s *Server) UserHandler(conn net.Conn, welcome string) {
	user := &User{
		Conn: conn,
	}
	user.Conn.Write([]byte(welcome))
	for {
		data, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("here")
			fmt.Println(err)
			return
		}
		data = strings.TrimSpace(data)
		currtime := time.Now().Format("[2006-01-02 15:04:05]")
		fmt.Printf("DEBUG: user.Name before check: '%v'\n", user.Name)
		if user.Name == "" {
			addingerr := s.AddUser(user, data)
			fmt.Println(addingerr)
			if addingerr != "ok" {
				user.Conn.Write([]byte(addingerr + "[ENTER YOUR NAME]:"))
			}
			s.Channel <- fmt.Sprintf("%v has joined our chat...", user.Name)
			continue
		}
		user.Conn.Write([]byte(fmt.Sprintf("%v[%v]:\n", currtime, user.Name)))
	}
}

func (s *Server) AddUser(user *User, name string) string {
	valid := ValidName(s, name)
	if valid != "ok" {
		return valid
	}
	user.Name = name
	s.Mu.Lock()
	s.Users = append(s.Users, user)
	for _, usr := range s.Users {
		fmt.Println(usr.Name)
	}
	s.Mu.Unlock()
	return "ok"
}
