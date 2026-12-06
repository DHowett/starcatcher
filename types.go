package main

import "time"

type Source int

const (
	GitHub Source = iota
)

type SourceIDPair struct {
	Source string `json:"src"`
	ID     int64  `json:"rid"`
}

type MirrorMetadata struct {
	Version   int       `json:"ver"`
	StarredAt time.Time `json:"sat"`
	SourceIDPair
}
