package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

type client struct {
	conn net.Conn
	nick string
	room string
	out  chan string
}

// ChatServer mengelola banyak klien TCP, nickname, room, dan shutdown rapi.
type ChatServer struct {
	mu      sync.Mutex
	clients map[*client]bool
	ln      net.Listener
	wg      sync.WaitGroup
}

func NewChatServer() *ChatServer {
	return &ChatServer{clients: make(map[*client]bool)}
}

func (s *ChatServer) Start(addr string) (net.Addr, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s.ln = ln
	s.wg.Add(1)
	go s.acceptLoop()
	return ln.Addr(), nil
}

func (s *ChatServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go s.handleConn(conn)
	}
}

func (s *ChatServer) broadcast(room, msg string, exclude *client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.clients {
		if c.room == room && c != exclude {
			select {
			case c.out <- msg:
			default:
			}
		}
	}
}

func (s *ChatServer) register(c *client) {
	s.mu.Lock()
	s.clients[c] = true
	s.mu.Unlock()
}

func (s *ChatServer) unregister(c *client) {
	s.mu.Lock()
	if s.clients[c] {
		delete(s.clients, c)
		close(c.out)
	}
	s.mu.Unlock()
}

func (s *ChatServer) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	c := &client{
		conn: conn,
		nick: conn.RemoteAddr().String(),
		room: "umum",
		out:  make(chan string, 32),
	}
	s.register(c)
	defer func() {
		s.broadcast(c.room, fmt.Sprintf("* %s keluar dari #%s", c.nick, c.room), c)
		s.unregister(c)
	}()

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for msg := range c.out {
			if _, err := fmt.Fprintln(conn, msg); err != nil {
				return
			}
		}
	}()

	c.out <- "Selamat datang di chatroom! Perintah: /nick <nama>, /join <room>, /quit"
	s.broadcast(c.room, fmt.Sprintf("* %s bergabung ke #%s", c.nick, c.room), c)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/nick ") {
			newNick := strings.TrimSpace(strings.TrimPrefix(line, "/nick "))
			if newNick != "" {
				old := c.nick
				c.nick = newNick
				s.broadcast(c.room, fmt.Sprintf("* %s mengganti nama menjadi %s", old, newNick), nil)
			}
		} else if strings.HasPrefix(line, "/join ") {
			newRoom := strings.TrimSpace(strings.TrimPrefix(line, "/join "))
			if newRoom != "" {
				oldRoom := c.room
				s.broadcast(oldRoom, fmt.Sprintf("* %s pindah ke #%s", c.nick, newRoom), c)
				s.mu.Lock()
				c.room = newRoom
				s.mu.Unlock()
				c.out <- fmt.Sprintf("* Anda masuk ke #%s", newRoom)
				s.broadcast(newRoom, fmt.Sprintf("* %s bergabung ke #%s", c.nick, newRoom), c)
			}
		} else if line == "/quit" {
			break
		} else {
			s.broadcast(c.room, fmt.Sprintf("[#%s] %s: %s", c.room, c.nick, line), nil)
		}
	}
	<-writerDone
}

func (s *ChatServer) Shutdown() {
	if s.ln != nil {
		_ = s.ln.Close()
	}
	s.mu.Lock()
	for c := range s.clients {
		select {
		case c.out <- "* Server dimatikan. Sampai jumpa!":
		default:
		}
		_ = c.conn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func main() {
	addr := flag.String("addr", ":9000", "Alamat TCP server chat")
	flag.Parse()

	srv := NewChatServer()
	actual, err := srv.Start(*addr)
	if err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
	log.Printf("chatroom aktif di %s", actual)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("Menutup server chatroom secara rapi...")
	srv.Shutdown()
}
