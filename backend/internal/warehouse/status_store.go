package warehouse

import "sync"

type OrderStatusStore struct {
	mu      sync.RWMutex
	picking map[string]struct{}
}

func NewOrderStatusStore() *OrderStatusStore {
	return &OrderStatusStore{
		picking: make(map[string]struct{}),
	}
}

// TandaiPicking mengembalikan false jika pesanan sudah pernah diambil.
func (s *OrderStatusStore) TandaiPicking(orderID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ada := s.picking[orderID]; ada {
		return false
	}

	s.picking[orderID] = struct{}{}
	return true
}

func (s *OrderStatusStore) SudahPicking(orderID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ada := s.picking[orderID]
	return ada
}
