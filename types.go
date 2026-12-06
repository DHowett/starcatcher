package main

type Source int

const (
	GitHub Source = iota
)

type MirrorMetadata struct {
	Version      int    `json:"ver"`
	Source       string `json:"src"`
	SourceRepoID int64  `json:"rid"`
}
