package feed

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/skrassiev/meerkat/telega"
)

type chattableFileUploader struct {
	tgbotapi.PhotoConfig
	io.Closer
}

func (m chattableFileUploader) Close() error {
	return m.Closer.Close()
}

// SetChatID
func (c chattableFileUploader) SetChatID(chatID int64) {
	c.BaseChat.ChatID = chatID
}

const pictureAttempts = 3

func getRemotePicture(ctx context.Context, url string, delay time.Duration) (io.ReadCloser, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	for attempt := 1; attempt <= pictureAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
		var resp *http.Response
		resp, err = client.Do(req)
		if err == nil {
			if resp.StatusCode == http.StatusOK {
				return resp.Body, nil
			}
			resp.Body.Close()
			err = fmt.Errorf("image source returned %s", resp.Status)
		}
	}
	return nil, fmt.Errorf("fetch picture after %d attempts: %w", pictureAttempts, err)
}

// GetPictureByURL serves an image from a remote URL.
func GetPictureByURL(fileURL string) telega.CommandHandler {
	return pictureHandler(fileURL, 2*time.Second)
}

func pictureHandler(fileURL string, delay time.Duration) telega.CommandHandler {
	return func(ctx context.Context, cmd *tgbotapi.Message, _ *tgbotapi.BotAPI) (response telega.ChattableCloser, _ error) {
		body, err := getRemotePicture(ctx, fileURL, delay)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			// Returning a handler error would restart the bot's unlimited retry loop.
			msg := tgbotapi.NewMessage(cmd.Chat.ID, "Could not fetch the picture. Please try again later.")
			return &telega.ChattableText{MessageConfig: msg}, nil
		}
		return chattableFileUploader{tgbotapi.NewPhoto(cmd.Chat.ID, tgbotapi.FileReader{
			Name:   "dacha.jpg",
			Reader: body,
		}), body}, nil
	}
}
