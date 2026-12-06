package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	gt "gitea.dev/sdk"
	"github.com/google/go-github/github"
	log "github.com/sirupsen/logrus"
)

type destRepoWithMetadata struct {
	*gt.Repository
	Metadata *MirrorMetadata
}

func newParsedRepo(r *gt.Repository) *destRepoWithMetadata {
	sr := &destRepoWithMetadata{
		Repository: r,
	}
	if r.Description != "" {
		err := json.Unmarshal([]byte(r.Description), &sr.Metadata)
		if err != nil {
			log.WithField("repo", r.FullName).Info("failed to parse extra mirror info", err)
		}

	}
	return sr
}

type Planner struct {
	sourceRepos []*github.StarredRepository
	destRepos   []*destRepoWithMetadata
}

type Plan struct{}

func (p *Planner) AddSourceRepositories(repos []*github.StarredRepository) {
	p.sourceRepos = append(p.sourceRepos, repos...)
}

func (p *Planner) AddDestinationRepositories(repos []*gt.Repository) {
	for _, v := range repos {
		p.destRepos = append(p.destRepos, newParsedRepo(v))
	}
}

func (p *Planner) Plan(ctx context.Context) (*Plan, error) {
	_ = ctx
	giteaRepoSet := intoMapFunc(p.destRepos, func(r *destRepoWithMetadata) string {
		return r.FullName
	})

	giteaMirrorsByOriginalUrl := intoMapFunc(p.destRepos, func(r *destRepoWithMetadata) string {
		return r.OriginalURL
	})

	for _, v := range p.sourceRepos {
		fn := v.Repository.GetFullName()
		logger := log.WithField("src", fn)

		if m, ok := giteaMirrorsByOriginalUrl[v.Repository.GetCloneURL()]; ok {
			logger.WithFields(log.Fields{
				"match": "clone_url",
				"dest":  m.FullName,
			}).Print("repo found")
			continue
		}

		destNamespace, destName := v.Repository.GetOwner().GetLogin(), v.Repository.GetName()
		if opts.GiteaDestNamespace != "" {
			destName = fmt.Sprintf("%s-%s", destNamespace, destName)
			destNamespace = opts.GiteaDestNamespace
		}

		n := fmt.Sprintf("%s/%s", destNamespace, destName)
		logger = logger.WithField("dest", n)

		if _, ok := giteaRepoSet[n]; ok {
			logger.WithField("match", "name").Print("repo found")
		} else {
			logger.Warn("repo needs mirroring")
		}
	}

	return nil, errors.New("Unimplemented")
}
