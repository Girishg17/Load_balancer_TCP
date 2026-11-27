package balancer

import (
	"errors"
	"fmt"
	"net"
	"sync/atomic"
)

type Backend struct {
	Address string
}

type RoundRobin struct {
	backends []Backend
	next     atomic.Uint64
}

func NewRoundRobin(addresses []string) (*RoundRobin, error) {
	if len(addresses) == 0 {
		return nil, errors.New("no backends")
	}
	backends := make([]Backend, 0, len(addresses))

	for _, addr := range addresses {
		if _, _, err := net.SplitHostPort(addr); err != nil {
			fmt.Println("invalid backend address:", addr)
			return nil, err
		}
		backends = append(backends, Backend{Address: addr})
	}
	return &RoundRobin{
		backends: backends,
	}, nil

}

func (r *RoundRobin) Next() Backend {
	index := (r.next.Add(1) - 1) % uint64(len(r.backends))
	return r.backends[index]
}
