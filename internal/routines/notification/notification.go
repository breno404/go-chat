package notification

import (
	"fmt"
	"time"
)

type Notification struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Seen      bool   `json:"seen"`
	Deleted   bool   `json:"deleted"`
	// Add any other fields you need

}

type NotificationChannel struct {
	Notification Notification
	// Add any other fields you need

}

func GetNotification(channel chan NotificationChannel) {
	i := 0
	for {
		i++
		time.Sleep(time.Second * 5)
		channel <- NotificationChannel{
			Notification{
				ID:        string(rune(i)),
				Title:     fmt.Sprintf("Notification Title %d", i),
				Message:   fmt.Sprintf("Notification Message %d", i),
				CreatedAt: time.Now().Format(time.RFC3339),
				UpdatedAt: time.Now().Format(time.RFC3339),
				Seen:      false,
				Deleted:   false,
			},
		}
	}
}
