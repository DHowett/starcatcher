package main

import (
	"context"
	"encoding/json"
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
			log.WithField("repo", r.FullName).Info("failed to parse extra mirror info: ", err)
		}

	}
	return sr
}

type Planner struct {
	sourceRepos []*github.StarredRepository
	destRepos   []*destRepoWithMetadata
}

type PlanItem struct {
	Metadata *MirrorMetadata
	Source   *github.StarredRepository

	// One or the other
	DestRepo *destRepoWithMetadata
	DestName [2]string
}

type Plan struct {
	NewMirrors []*PlanItem
	Repairs    []*PlanItem
}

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
	destReposByName := intoMapFunc(p.destRepos, func(r *destRepoWithMetadata) string {
		return r.FullName
	})

	destReposByOriginalUrl := intoMapFunc(p.destRepos, func(r *destRepoWithMetadata) string {
		return r.OriginalURL
	})

	destReposByOriginID := intoMapFunc(p.destRepos, func(r *destRepoWithMetadata) SourceIDPair {
		if r.Metadata != nil {
			return r.Metadata.SourceIDPair
		}
		return SourceIDPair{}
	})

	pl := &Plan{}

	for _, v := range p.sourceRepos {
		fn := v.Repository.GetFullName()
		logger := log.WithField("src", fn)

		srid := SourceIDPair{"github", v.Repository.GetID()}
		if m, ok := destReposByOriginID[srid]; ok {
			logger.WithFields(log.Fields{
				"match": "repo_id",
				"dest":  m.FullName,
			}).Debug("repo found")
			continue
		}

		item := &PlanItem{
			Metadata: &MirrorMetadata{
				SourceIDPair: srid,
				Version:      0,
				StarredAt:    v.StarredAt.Time,
			},
			Source: v,
		}

		// Found by name or origin: add to repair list
		if m, ok := destReposByOriginalUrl[v.Repository.GetCloneURL()]; ok {
			logger.WithFields(log.Fields{
				"match": "clone_url",
				"dest":  m.FullName,
			}).Print("repo found, in need of repair")

			if m.Metadata != nil {
				continue
			}

			item.DestRepo = m
		}

		if item.DestRepo == nil {
			destNamespace, destName := v.Repository.GetOwner().GetLogin(), v.Repository.GetName()
			if opts.GiteaDestNamespace != "" {
				destName = fmt.Sprintf("%s-%s", destNamespace, destName)
				destNamespace = opts.GiteaDestNamespace
			}

			n := fmt.Sprintf("%s/%s", destNamespace, destName)
			logger = logger.WithField("dest", n)

			if m, ok := destReposByName[n]; ok {
				logger.WithField("match", "name").Print("repo found, in need of repair")
				if m.Metadata != nil {
					continue
				}

				item.DestRepo = m
			} else {
				item.DestName = [2]string{destNamespace, destName}
			}
		}

		if item.DestRepo != nil {
			// repair items have an existing repo
			pl.Repairs = append(pl.Repairs, item)
		} else {
			pl.NewMirrors = append(pl.NewMirrors, item)
		}
	}

	return pl, nil
}

func (p *Plan) Empty() bool {
	return len(p.NewMirrors) == 0 && len(p.Repairs) == 0
}
