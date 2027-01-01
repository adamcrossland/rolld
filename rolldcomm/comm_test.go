package rolldcomm

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestVersionRepliesOnlyToIssuer(t *testing.T) {
	peers := make(chan *websocket.Conn, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		peers <- conn
	}))
	defer server.Close()

	session := &CommSession{
		Connections: make(map[string]*ConnectionInfo),
		Commands:    make(chan string, 2),
	}
	clients := make(map[string]*websocket.Conn)
	for _, id := range []string{"alice", "bob"} {
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		clients[id] = client
		peer := <-peers
		defer peer.Close()
		session.Connections[id] = &ConnectionInfo{ID: id, Name: id, Connection: peer}
	}

	session.Commands <- "alice version"
	// A following broadcast lets us check Bob's first message without waiting for silence.
	session.Commands <- "0 members"
	close(session.Commands)
	sharedProcessor(session)

	for id, want := range map[string]string{
		"alice": "rolld " + version,
		"bob":   "members\n" + session.members,
	} {
		if err := clients[id].SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		kind, message, err := clients[id].ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if kind != websocket.TextMessage || string(message) != want {
			t.Errorf("%s got %q (type %d), want text %q", id, message, kind, want)
		}
	}
}
