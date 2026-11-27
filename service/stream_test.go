package service

import (
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"spamd/service/config"
)

func TestConstructFileWatcher(t *testing.T) {
	var want string
	var got string

	watcher := newFileWatcher()
	if watcher == nil {
		t.Error("got <nil>; want &FileWatcher{}")
	}

	want = "map[string]*service.connCluster"
	got = reflect.TypeOf(watcher.files).String()
	if got != want {
		t.Errorf("got %s; want %s", got, want)
	}

	want = "*sync.Mutex"
	got = reflect.TypeOf(&watcher.lock).String()
	if got != want {
		t.Errorf("got %s; want %s", got, want)
	}
}

func TestAddNewConnection(t *testing.T) {
	watcher := newFileWatcher()
	// Create mock ws connection.
	c := &websocket.Conn{}

	// 1. test add to empty set
	file1 := "first.txt"
	conn := watcher.AddConn(file1, time.Time{}, c)
	if _, ok := watcher.files[file1]; !ok {
		t.Errorf("Connection for %s should be added. Got not found in map.", file1)
	}
	if conn == nil {
		t.Error("got <nil>; want *conn returned on AddConn()")
	}

	// 2. add to non-empty set
	watcher.AddConn(file1, time.Time{}, c) // add another connection to same file
	if cluster := watcher.files[file1]; len(cluster.conns) != 2 {
		t.Errorf("Want 2 connections under %s. Got %d.", file1, len(cluster.conns))
	}

	// 3. add to another empty set
	file2 := "second.txt"
	conn = watcher.AddConn(file2, time.Time{}, c)
	cluster, ok := watcher.files[file2]
	if !ok {
		t.Errorf("Connection for %s should be added. Got non-found in map.", file2)
	}
	if len(cluster.conns) != 1 {
		t.Errorf("Want single connection under %s. Got %d.", file2, len(cluster.conns))
	}
}

type MockWebsocketConn struct{}

func (c *MockWebsocketConn) Close() error {
	return nil
}

func (c *MockWebsocketConn) ReadMessage() (messageType int, p []byte, err error) {
	return 0, nil, nil
}

func (c *MockWebsocketConn) WriteMessage(messageType int, data []byte) error {
	return nil
}

func TestDeleteConnection(t *testing.T) {
	watcher := newFileWatcher()
	file := "test.md"

	targetConn := newConn(&MockWebsocketConn{})

	// Initially no connections in map.
	watcher.files[file] = &connCluster{}

	// 1. try delete on empty set
	err := watcher.DeleteConn(file, targetConn)
	if err == nil {
		t.Error("got <nil>; want error.")
	}

	// 2. delete existing conn
	watcher.files[file] = &connCluster{
		conns: []*conn{
			targetConn,
		},
	}

	err = watcher.DeleteConn(file, targetConn)
	if err != nil {
		t.Errorf("got %s; want <nil>.", err)
	}
	if len(watcher.files) != 0 {
		t.Errorf("got %d; want 0.", len(watcher.files))
	}
}

func TestMultipleAddConn(t *testing.T) {
	var files = []string{
		"foo.md",
		"foo.md",
		"abc.md",
	}
	var wg sync.WaitGroup

	watcher := newFileWatcher()
	for i := 0; i < len(files); i++ {
		file := files[i]
		wg.Add(1)
		go func() {
			watcher.AddConn(file, time.Time{}, &MockWebsocketConn{})
			wg.Done()
		}()
	}

	wg.Wait()

	// check contents of map
	if len(watcher.files) != 2 {
		t.Errorf("want 2 unique files; got %d", len(watcher.files))
	}
	if len(watcher.files["foo.md"].conns) != 2 {
		t.Errorf("want 2 connections under %s; got %d", "foo.md", len(watcher.files["foo.md"].conns))
	}
}

func createMockWsConn(resourceUri string, handler func(http.ResponseWriter, *http.Request)) (*httptest.Server, *websocket.Conn, error) {
	// Start a test server.
	s := httptest.NewServer(http.HandlerFunc(handler))

	// Connect to test server.
	u := "ws" + strings.TrimPrefix(s.URL, "http") + resourceUri
	ws, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		s.Close()
		return nil, nil, err
	}

	return s, ws, nil
}

func TestCloseConnection(t *testing.T) {
	file, _ := os.CreateTemp(".", "*")
	defer os.Remove(file.Name())

	watcher := newFileWatcher()
	resourceUri := config.RefreshPrefix + file.Name()[1:]

	finished := make(chan struct{})
	s, ws, err := createMockWsConn(resourceUri, func(w http.ResponseWriter, r *http.Request) {
		defer close(finished)
		watcher.RefreshContent(w, r)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ws.Close()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("closed tab handler stuck")
	}
}

func TestGetFirstPageOnConnect(t *testing.T) {
	file, _ := os.CreateTemp(".", "*")
	file.WriteString(`# First Page

An example tranformation of markdown contents into
actual HTML.

## XYZ
`)
	defer os.Remove(file.Name())

	watcher := newFileWatcher()

	resourceUri := config.RefreshPrefix + file.Name()[1:]

	s, ws, err := createMockWsConn(resourceUri, watcher.RefreshContent)
	defer s.Close()
	if err != nil {
		t.Error(err)
	}

	defer ws.Close()
	// Read from websocket.
	_, got, err := ws.ReadMessage()
	if err != nil {
		t.Errorf("Error reading websocket connection: %s", err)
	}

	want := `<h1 id="first-page">First Page</h1>
<p>An example tranformation of markdown contents into
actual HTML.</p>
<h2 id="xyz">XYZ</h2>
`
	if string(got) != want {
		t.Errorf("got %s; want %s", string(got), want)
	}
}

func TestWatcherNotificationsAndShutdown(t *testing.T) {
	path := t.TempDir() + "/file.md"
	if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	watcher := newFileWatcher()
	c := watcher.AddConn(path, time.Time{}, &MockWebsocketConn{})
	changes := watcher.changes()
	if len(changes) != 1 || changes[0] != (notification{c, write_success}) {
		t.Fatalf("unexpected update: %v", changes)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	changes = watcher.changes()
	if len(changes) != 1 || changes[0] != (notification{c, error_read}) {
		t.Fatalf("unexpected removal: %v", changes)
	}
	// No handler can receive this outstanding notification after the tab exits.
	returned := make(chan struct{})
	go func() { c.Trigger(changes[0].event); close(returned) }()
	watcher.CloseAllConn()
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown left notification blocked")
	}
}
