package main

import (
	"context"
	"time"
)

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

type Destination interface {
	HasNamespace(ctx context.Context, ns string) bool
	CreateNamespace(ctx context.Context, ns string) error
	SetRepoDescription(ctx context.Context, ns string, name string, description string) error
	CreateMirrorRepo(ctx context.Context, ns string, name string, cloneUrl string, sourceToken string, description string) error
}
