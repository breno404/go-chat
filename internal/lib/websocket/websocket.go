package websocket

import (
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
)

type ConnectionManager struct {
	connections map[string]*websocket.Conn
	mu          sync.RWMutex
}

var Manager = &ConnectionManager{
	connections: make(map[string]*websocket.Conn),
}

func (m *ConnectionManager) Add(userID string, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connections[userID] = conn
	fmt.Printf("Connection added for %s. Total connections: %d\n", userID, len(m.connections))
}

func (m *ConnectionManager) Remove(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Check if the connection exists before trying to close it.
	if conn, ok := m.connections[userID]; ok {
		// It's good practice to close the connection when removing it.
		conn.Close()
		delete(m.connections, userID)
		fmt.Printf("Connection removed for %s. Total connections: %d\n", userID, len(m.connections))
	}
}

func (m *ConnectionManager) Get(userID string) (*websocket.Conn, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.connections[userID]

	return conn, ok
}

func (m *ConnectionManager) GetAll() map[string]*websocket.Conn {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.connections
}
