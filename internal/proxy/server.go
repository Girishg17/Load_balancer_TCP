package proxy

import (
	"context"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"tcp_lb/internal/balancer"
	"time"
)

type Server struct {
	listenAddr  string
	balancer    *balancer.RoundRobin
	dialTimeout time.Duration
	logger      *log.Logger

	active atomic.Int64
	wg     sync.WaitGroup
}

func NewServer(
	address string,
	balancer *balancer.RoundRobin,
	logger *log.Logger,
) *Server {
	return &Server{
		listenAddr:  address,
		balancer:    balancer,
		dialTimeout: 3 * time.Second,
		logger:      logger,
	}
}

func (s *Server) Serve(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return err
	}

	s.logger.Println("NetForge listening on", s.listenAddr)

	stop := make(chan struct{})

	go func() {
		select {
		case <-ctx.Done():
			listener.Close()
		case <-stop:
		}
	}()

	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}

			s.logger.Println("Accept error:", err)
			continue
		}

		s.wg.Add(1)

		go func() {
			defer s.wg.Done()
			s.handleClient(client)
		}()
	}

	close(stop)
	listener.Close()
	s.wg.Wait()

	return nil
}

func (s *Server) handleClient(client net.Conn) {
	defer client.Close()

	s.active.Add(1)
	defer s.active.Add(-1)

	backend := s.balancer.Next()

	s.logger.Println("Selected backend:", backend.Address)

	upstream, err := net.DialTimeout(
		"tcp",
		backend.Address,
		s.dialTimeout,
	)

	if err != nil {
		s.logger.Println("Backend connection failed:", err)
		return
	}

	defer upstream.Close()

	s.logger.Println("Client connected to", backend.Address)

	done := make(chan struct{}, 2)

	// Client -> Backend
	go func() {
		io.Copy(upstream, client)

		if tcp, ok := upstream.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}

		done <- struct{}{}
	}()

	// Backend -> Client
	go func() {
		io.Copy(client, upstream)

		if tcp, ok := client.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}

		done <- struct{}{}
	}()

	<-done
	<-done
}

func (s *Server) ActiveConnections() int64 {
	return s.active.Load()
}
