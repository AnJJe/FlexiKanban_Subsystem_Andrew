package websocket 
 
import ( 
    "testing" 
    "time" 
) 
 
func TestClientAllowRateLimit(t *testing.T) { 
    client := &Client{send: make(chan []byte, 2), closed: make(chan struct{})} 
    client.ConfigureLimits(1024, 2, time.Hour) 
    if !client.Allow() { t.Fatal("first allow should pass") } 
    if !client.Allow() { t.Fatal("second allow should pass") } 
    if client.Allow() { t.Fatal("third allow should be blocked") } 
} 
 
func TestClientEnqueueClosedChannel(t *testing.T) { 
    client := &Client{send: make(chan []byte, 1), closed: make(chan struct{})} 
    if !client.Enqueue([]byte("ok")) { t.Fatal("enqueue should work for open client") } 
    close(client.closed) 
    if client.Enqueue([]byte("x")) { t.Fatal("enqueue should fail for closed client") } 
}
