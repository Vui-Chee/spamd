package service

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"spamd/internal/sys"
	"spamd/service/config"

	"github.com/gorilla/websocket"
)

const (

	// Messages for each connection.
	write_success = "success"
	error_read    = "error_read"
	close_conn    = "close"
)

// This interface is created following the API in
// gorilla/websocket. Only contains methods that will
// be used in the tool.
//
// This allows the connection to be mocked during
// testing.
type websocketConn interface {
	Close() error
	ReadMessage() (messageType int, p []byte, err error)
	WriteMessage(messageType int, data []byte) error
}

type conn struct {
	// This channel acts as an event queue.
	// Any event that occurs on the WS connection may
	// trigger actions in other goroutines. So this
	// channel help facilitate that.
	Ch   chan string
	done chan struct{}

	// gorilla/websocket
	Conn websocketConn
}

func (c *conn) Trigger(event string) error {
	if event == write_success ||
		event == close_conn ||
		event == error_read {
		select {
		case c.Ch <- event:
		case <-c.done:
		}
		return nil
	}
	return fmt.Errorf("No such connection event.")
}

func newConn(c websocketConn) *conn {
	return &conn{
		Ch:   make(chan string),
		done: make(chan struct{}),
		Conn: c,
	}
}

func (c *conn) SendText(content []byte) error {
	return c.Conn.WriteMessage(websocket.TextMessage, content)
}

func (c *conn) SendConvertedMarkdownFromFile(filepath string) error {
	content, err := convertMarkdownToHTML(filepath)
	if err != nil {
		return err
	}

	err = c.SendText(content)
	if err != nil {
		return err
	}
	return nil
}

// Only the caller that removes this connection from the registry closes it.
func (c *conn) close() {
	close(c.done)
	c.Conn.Close()
}

type connCluster struct {
	Lastmodifed time.Time
	conns       []*conn
}

type fileWatcher struct {
	// Represents a set of connections per filepath (key).
	files map[string]*connCluster

	// Use single crude lock over all shared data structures. For this
	// simple use case where only one user read/writes to markdown file,
	// it is not required to have a performant locking mechanism.
	lock sync.Mutex

	// Number of milliseconds between each subsequent file reads.
	watchInv time.Duration
}

func (f *fileWatcher) AddConn(filepath string, modtime time.Time, c websocketConn) *conn {
	f.lock.Lock()
	defer f.lock.Unlock()

	newConn := newConn(c)
	cluster, ok := f.files[filepath]
	if !ok {
		f.files[filepath] = &connCluster{
			Lastmodifed: modtime,
			conns: []*conn{
				newConn,
			},
		}
	} else {
		cluster.conns = append(cluster.conns, newConn)
	}

	return newConn
}

func (f *fileWatcher) DeleteConn(filepath string, target *conn) error {
	f.lock.Lock()
	if cluster := f.files[filepath]; cluster != nil {
		for i, c := range cluster.conns {
			if c != target {
				continue
			}
			cluster.conns = append(cluster.conns[:i], cluster.conns[i+1:]...)
			if len(cluster.conns) == 0 {
				delete(f.files, filepath)
			}
			f.lock.Unlock()
			target.close()
			return nil
		}
	}
	f.lock.Unlock()
	return fmt.Errorf("connection not found for %s", filepath)
}

func (f *fileWatcher) CloseAllConn() {
	f.lock.Lock()
	files := f.files
	f.files = make(map[string]*connCluster)
	f.lock.Unlock()
	for _, cluster := range files {
		for _, c := range cluster.conns {
			c.close()
		}
	}
}

func (f *fileWatcher) RefreshContent(w http.ResponseWriter, r *http.Request) {
	// Get the path relative to the directory where the tool is run.
	// '+1' to skip the leading '/'.
	uri := r.URL.Path
	filepath, err := filepath.EvalSymlinks(uri[len(config.RefreshPrefix)+1:])
	if err != nil {
		return
	}

	modtime, err := sys.Modtime(filepath)
	if err != nil {
		return
	}

	// Create new websocket connection.
	var upgrader = websocket.Upgrader{}
	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Add mapping storing the connection.
	conn := f.AddConn(filepath, modtime, wsConn)
	defer f.DeleteConn(filepath, conn) // Close() will be called here

	// Read first page
	if err := conn.SendConvertedMarkdownFromFile(filepath); err != nil {
		log.Println(err)
		return
	}

	// Listen for close connection.
	//
	// NOTE:
	// You must listen inside another goroutine, since
	// ReadMessage() is blocking.
	go func() {
		conn.Conn.ReadMessage()
		conn.Trigger(close_conn)
	}()
	for {
		select {
		case <-conn.done:
			return
		case msg := <-conn.Ch:
			if msg == error_read {
				// Deferred cleanup removes this connection.
				log.Printf("Error watching file. %s is either deleted/renamed/moved.\n", filepath)
				return
			}

			if msg == write_success {
				if err := conn.SendConvertedMarkdownFromFile(filepath); err != nil {
					log.Println(err)
					return
				}
			}

			if msg == close_conn {
				log.Printf("Closed tab for %s\n", filepath)
				return
			}
		}
	}
}

type notification struct {
	conn  *conn
	event string
}

func (f *fileWatcher) changes() []notification {
	f.lock.Lock()
	defer f.lock.Unlock()
	var pending []notification
	for path, cluster := range f.files {
		modtime, err := sys.Modtime(path)
		event := write_success
		if err != nil {
			event = error_read
		} else {
			if cluster.Lastmodifed.Equal(modtime) {
				continue
			}
			cluster.Lastmodifed = modtime
			fmt.Printf("%s was modified at: %s\n", path, time.Now().Local())
		}
		for _, c := range cluster.conns {
			pending = append(pending, notification{c, event})
		}
	}
	return pending
}

func (f *fileWatcher) Watch() {
	go func() {
		for {
			time.Sleep(f.watchInv)
			for _, change := range f.changes() {
				change.conn.Trigger(change.event)
			}
		}
	}()
}

func newFileWatcher() *fileWatcher {
	return &fileWatcher{files: make(map[string]*connCluster), watchInv: 300 * time.Millisecond}
}
