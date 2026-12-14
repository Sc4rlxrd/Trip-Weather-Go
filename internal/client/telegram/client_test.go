package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSend(t *testing.T) {
	type captured struct{ path, chatID, text string }
	got := make(chan captured, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ChatID string `json:"chat_id"`
			Text   string `json:"text"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		got <- captured{r.URL.Path, body.ChatID, body.Text}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(srv.Client(), srv.URL, "TOKEN123", "42")
	if err := c.Send(context.Background(), "olá"); err != nil {
		t.Fatal(err)
	}

	select {
	case req := <-got:
		if req.path != "/botTOKEN123/sendMessage" || req.chatID != "42" || req.text != "olá" {
			t.Errorf("request = %+v", req)
		}
	case <-time.After(time.Second):
		t.Fatal("servidor não recebeu a requisição")
	}
}

func TestSendErrors(t *testing.T) {
	t.Run("status de erro traz a descrição", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
		}))
		defer srv.Close()

		err := New(srv.Client(), srv.URL, "t", "1").Send(context.Background(), "x")
		if err == nil || !strings.Contains(err.Error(), "Unauthorized") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("falha de rede não vaza o token", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		url := srv.URL
		srv.Close() // conexão recusada

		err := New(http.DefaultClient, url, "SECRET-TOKEN", "1").Send(context.Background(), "x")
		if err == nil {
			t.Fatal("esperava erro")
		}
		if strings.Contains(err.Error(), "SECRET-TOKEN") {
			t.Errorf("o erro vazou o token: %v", err)
		}
	})
}
