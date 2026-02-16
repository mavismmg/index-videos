package domain

import "time"

type Transcript struct {
	ID        int       `json:"id"`
	VideoID   int       `json:"video_id"`
	Content   string    `json:"content"`
	Segments  []Snippet `json:"segments"`
	CreatedAt time.Time `json:"created_at"`
}
