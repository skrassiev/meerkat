package feed

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/skrassiev/meerkat/telega"
)

func TestPictureSourceUnavailable(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	cmd := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 42}}
	response, err := pictureHandler(server.URL, 0)(context.Background(), cmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Close()
	msg, ok := response.(*telega.ChattableText)
	if !ok || msg.ChatID != 42 || msg.Text == "" {
		t.Fatalf("expected an error reply, got %T", response)
	}
	if got := atomic.LoadInt32(&requests); got != 3 {
		t.Fatalf("got %d requests, want 3", got)
	}
}

func TestPictureSourceRecovers(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		io.WriteString(w, "image")
	}))
	defer server.Close()
	cmd := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 42}}
	response, err := pictureHandler(server.URL, 0)(context.Background(), cmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Close()
	photo := response.(chattableFileUploader)
	data, err := io.ReadAll(photo.File.(tgbotapi.FileReader).Reader)
	if err != nil || string(data) != "image" {
		t.Fatalf("got %q, %v", data, err)
	}
}

func TestPictureSourceCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 42}}
	_, err := GetPictureByURL("http://127.0.0.1/")(ctx, cmd, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
}

func TestPictureSourceConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer server.Close()
	cmd := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 42}}
	response, err := pictureHandler(server.URL, 0)(context.Background(), cmd, nil)
	if err != nil {
		t.Fatalf("a command error would restart the outer retry loop: %v", err)
	}
	if _, ok := response.(*telega.ChattableText); !ok {
		t.Fatalf("expected an error reply, got %T", response)
	}
}
