package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const (
	DefaultBaseURL = "https://api.telegram.org"
	maxTextRunes   = 4096 // limite da API por mensagem
)

type Client struct {
	http    *http.Client
	baseURL string
	token   string
	chatID  string
}

func New(httpClient *http.Client, baseURL, token, chatID string) *Client {
	return &Client{http: httpClient, baseURL: baseURL, token: token, chatID: chatID}
}

// Send envia texto puro (sem parse_mode), então o conteúdo do usuário não vira markup.
func (c *Client) Send(ctx context.Context, text string) error {
	if r := []rune(text); len(r) > maxTextRunes {
		text = string(r[:maxTextRunes])
	}
	payload, err := json.Marshal(struct {
		ChatID string `json:"chat_id"`
		Text   string `json:"text"`
	}{c.chatID, text})
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", c.baseURL, c.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("telegram: build request: %w", scrub(err))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram: send: %w", scrub(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var body struct {
			Description string `json:"description"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&body)
		return fmt.Errorf("telegram: status %d: %s", resp.StatusCode, body.Description)
	}
	return nil
}

// scrub remove a URL do erro: ela contém o token do bot e iria parar nos logs.
func scrub(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
