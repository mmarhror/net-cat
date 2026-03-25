package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

type User struct {
	Name string
	Conn net.Conn
}

type Server struct {
	Mut     sync.Mutex
	Users   []*User
	History []string
}

var s = &Server{
	History: []string{},
}

func (s *Server) ChatIsFull() bool {
	s.Mut.Lock()
	defer s.Mut.Unlock()
	return len(s.Users) >= 10
}

func UserHandler(conn net.Conn, welcome string) {
	user := &User{
		Conn: conn,
	}

	if s.ChatIsFull() {
		user.Conn.Write([]byte("Chat is full :(\n"))
		user.Conn.Close()
		return
	}
	user.Conn.Write([]byte(welcome))
	for {
		data, err := bufio.NewReader(conn).ReadString('\n')
		currtime := time.Now().Format("[2006-01-02 15:04:05]")
		if err == io.EOF {
			s.RmUser(user)
			s.MessagesBroadcast(fmt.Sprintf("%v has left our chat...", user.Name), currtime, user)
			return
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		data = strings.TrimSpace(data)
		if user.Name == "" {
			if !s.ValidName(user, data) {
				data = ""
			}
			if data == "" {
				user.Conn.Write([]byte("[ENTER YOUR NAME]:"))
				continue
			}
			s.AddUser(user, data)
			s.HistoryBroadcast(user)
			s.MessagesBroadcast(fmt.Sprintf("%v has joined our chat...", user.Name), currtime, user)
			continue
		}
		if strings.HasPrefix(data, "/name ") {
			data = strings.TrimPrefix(data, "/name ")
			if s.ValidName(user, data) {
				oldname := user.Name
				user.Name = data
				s.MessagesBroadcast(fmt.Sprintf("%v changed their name to %v", oldname, data), currtime, user)
			}
			continue
		}
		msg := fmt.Sprintf("%v[%v]:%v", currtime, user.Name, data)
		if !ValidMsg(data) {
			msg = "text contains unsupported character(s) <ReadMe>"
			user.Conn.Write([]byte(fmt.Sprintf("%v\n%v[%v]:", msg, currtime, user.Name)))
			continue
		}
		s.MessagesBroadcast(msg, currtime, user)
		s.History = append(s.History, msg+"\n")
	}
}

func (s *Server) AddUser(user *User, name string) {
	user.Name = name
	s.Mut.Lock()
	s.Users = append(s.Users, user)
	s.Mut.Unlock()
}

func (s *Server) RmUser(user *User) {
	s.Mut.Lock()
	defer s.Mut.Unlock()
	newUsers := []*User{}
	for _, usr := range s.Users {
		if usr != user {
			newUsers = append(newUsers, usr)
		}
	}
	s.Users = newUsers
}

// Displays all chat's history to user.
func (s *Server) HistoryBroadcast(user *User) {
	s.Mut.Lock()
	for _, msg := range s.History {
		user.Conn.Write([]byte(msg))
	}
	s.Mut.Unlock()
}

// Broadcasts the messages.
func (s *Server) MessagesBroadcast(msg, currtime string, user *User) {
	s.Mut.Lock()
	for _, usr := range s.Users {
		if usr.Name != user.Name {
			usr.Conn.Write([]byte("\n" + msg + "\n"))
		}
		usr.Conn.Write([]byte(fmt.Sprintf("%v[%v]:", currtime, usr.Name)))
	}
	s.Mut.Unlock()
}
