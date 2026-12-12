package models

import "time"

// PushSubscription is a browser that asked for the cockpit's notifications (settings › Notifications).
type PushSubscription struct {
	ID           int64     `json:"id"`
	Endpoint     string    `json:"endpoint"`
	EndpointHash string    `json:"-"`
	P256dh       string    `json:"-"`
	Auth         string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
