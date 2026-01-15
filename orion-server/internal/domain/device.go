package domain

import "time"

type Device struct {
	ID        string
	Secret    string
	LastSeen  time.Time
	MessageQueue []interface{}
}
