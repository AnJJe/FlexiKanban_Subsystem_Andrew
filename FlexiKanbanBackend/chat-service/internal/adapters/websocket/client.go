package websocket

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// writeWait - дедлайн на запись в вебсокет.
	writeWait = 10 * time.Second
	// pongWait - время ожидания pong.
	pongWait = 60 * time.Second
	// pingPeriod - интервал ping сообщений.
	pingPeriod = (pongWait * 9) / 10
	// maxMessageSize - лимит размера сообщения по умолчанию.
	maxMessageSize = 64 * 1024
	// sendBufferSize - размер буфера исходящих сообщений.
	sendBufferSize = 64
)

// Client - обертка над вебсокет-соединением.
type Client struct {
	// conn - низкоуровневое вебсокет-соединение.
	conn *websocket.Conn
	// send - канал исходящих сообщений.
	send chan []byte
	// closed - сигнал закрытия.
	closed chan struct{}
	// once - защита от повторного закрытия.
	once sync.Once
	// maxMessageSize - лимит размера при чтении.
	maxMessageSize int64
	// rateLimit - лимит сообщений на окно.
	rateLimit int
	// rateWindow - окно лимита.
	rateWindow time.Duration
	// rateMu - защита счетчиков лимита.
	rateMu sync.Mutex
	// rateStart - время старта текущего окна.
	rateStart time.Time
	// rateCount - количество сообщений в окне.
	rateCount int
	// viewerMu - защита safe-mode данных клиента.
	viewerMu sync.RWMutex
	// viewerSafeMode - safe-mode конкретного websocket-клиента.
	viewerSafeMode bool
}

// NewClient - создает оболочку клиента.
func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		conn:   conn,
		send:   make(chan []byte, sendBufferSize),
		closed: make(chan struct{}),
	}
}

// ConfigureLimits - настройка лимитов пейлоада и скорости.
func (c *Client) ConfigureLimits(maxBytes int64, rateLimit int, window time.Duration) {
	if c == nil {
		return
	}
	// Устанавливаем лимиты только если они заданы.
	if maxBytes > 0 {
		c.maxMessageSize = maxBytes
	}
	if rateLimit > 0 {
		c.rateLimit = rateLimit
	}
	if window > 0 {
		c.rateWindow = window
	}
}

// SetViewerSafeMode stores viewer-specific safe mode for personalized broadcasts.
func (c *Client) SetViewerSafeMode(value bool) {
	if c == nil {
		return
	}
	c.viewerMu.Lock()
	c.viewerSafeMode = value
	c.viewerMu.Unlock()
}

// ViewerSafeMode returns viewer-specific safe mode for personalized broadcasts.
func (c *Client) ViewerSafeMode() bool {
	if c == nil {
		return false
	}
	c.viewerMu.RLock()
	defer c.viewerMu.RUnlock()
	return c.viewerSafeMode
}

// Enqueue - добавляет сообщение в очередь без блокировки.
func (c *Client) Enqueue(payload []byte) bool {
	select {
	case <-c.closed:
		return false
	default:
	}
	select {
	case c.send <- payload:
		return true
	default:
		return false
	}
}

// NextQueuedMessage returns one queued outbound payload without blocking.
func (c *Client) NextQueuedMessage() ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	select {
	case msg, ok := <-c.send:
		if !ok {
			return nil, false
		}
		return msg, true
	default:
		return nil, false
	}
}

// Close - закрывает соединение и канал отправки.
func (c *Client) Close() {
	if c == nil {
		return
	}
	c.once.Do(func() {
		close(c.closed)
		close(c.send)
		if c.conn != nil {
			_ = c.conn.Close()
		}
	})
}

// ReadPump - читает входящие сообщения и передает в обработчик.
func (c *Client) ReadPump(onMessage func([]byte), onClose func()) {
	if c == nil {
		return
	}
	defer func() {
		if onClose != nil {
			onClose()
		}
		c.Close()
	}()
	// Настраиваем лимиты и обработчик pong.
	readLimit := int64(maxMessageSize)
	if c.maxMessageSize > 0 {
		readLimit = c.maxMessageSize
	}
	c.conn.SetReadLimit(readLimit)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if onMessage != nil {
			onMessage(msg)
		}
	}
}

// Allow - проверяет лимит по количеству сообщений.
func (c *Client) Allow() bool {
	if c == nil || c.rateLimit <= 0 {
		return true
	}
	window := c.rateWindow
	if window <= 0 {
		window = time.Second
	}
	now := time.Now()
	c.rateMu.Lock()
	defer c.rateMu.Unlock()
	if c.rateStart.IsZero() || now.Sub(c.rateStart) >= window {
		c.rateStart = now
		c.rateCount = 0
	}
	if c.rateCount >= c.rateLimit {
		return false
	}
	c.rateCount++
	return true
}

// WritePump - отправляет исходящие сообщения и ping.
func (c *Client) WritePump() {
	if c == nil {
		return
	}
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			// Отправляем данные клиенту.
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			// Отправляем ping для поддержания соединения.
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.closed:
			return
		}
	}
}
