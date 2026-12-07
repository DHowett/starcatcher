package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	log "github.com/sirupsen/logrus"
)

func marshalMetadata(m *MirrorMetadata) (string, error) {
	b, err := json.Marshal(m)
	return string(b), err
}

func Apply(ctx context.Context, p *Plan, dest Destination) {
	namespaces := intoSetFunc(p.NewMirrors, func(p *PlanItem) string {
		if p.DestName[0] != "" {
			return p.DestName[0]
		}
		return ""
	})
	failedNamespaces := make(map[string]bool)

	for ns := range maps.Keys(namespaces) {
		l := log.WithField("namespace", ns)
		l.Debug("ensuring namespace")
		exists := dest.HasNamespace(ctx, ns)
		if !exists {
			err := dest.CreateNamespace(ctx, ns)
			if err != nil {
				l.Error("failed to create new namespace: ", err)
				failedNamespaces[ns] = true
			}
		}
	}

	// process repairs first (they'll be faster, so we can do them serially)
	for _, item := range p.Repairs {
		l := log.WithField("dest", item.DestRepo.FullName)
		desc, err := marshalMetadata(item.Metadata)
		if err != nil {
			l.Error("failed to marshal metadata: ", err)
			continue
		}

		err = dest.SetRepoDescription(ctx, item.DestRepo.Owner.UserName, item.DestRepo.Name, desc)

		if err != nil {
			l.Debug("failed to write metadata: ", err)
		}
	}

	for _, item := range p.NewMirrors {
		fn := fmt.Sprintf("%s/%s", item.DestName[0], item.DestName[1])
		l := log.WithFields(log.Fields{
			"dest": fn,
			"src":  item.Source.Repository.GetFullName(),
		})

		desc, err := marshalMetadata(item.Metadata)
		if err != nil {
			l.Error("failed to marshal metadata: ", err)
			continue
		}

		err = dest.CreateMirrorRepo(ctx, item.DestName[0], item.DestName[1], item.Source.Repository.GetCloneURL(), opts.GithubPat, desc)
		if err != nil {
			l.Error("failed to create mirror: ", err)
		}
	}
}
