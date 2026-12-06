package main

import (
	"context"
	"encoding/json"
	"maps"

	gt "gitea.dev/sdk"
	log "github.com/sirupsen/logrus"
)

func marshalMetadata(m *MirrorMetadata) (string, error) {
	b, err := json.Marshal(m)
	return string(b), err
}

func Apply(ctx context.Context, p *Plan, giteaClient *gt.Client) {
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
		existing, _, _ := giteaClient.Organizations.GetOrg(ctx, ns)
		if existing != nil {
			_, _, err := giteaClient.Organizations.CreateOrg(ctx, gt.CreateOrgOption{
				Name:       ns,
				Visibility: gt.VisibleTypePrivate,
			})
			if err != nil {
				l.Error("failed to create new namespace")
				failedNamespaces[ns] = true
			}
		}
	}

	// process repairs first (they'll be faster, so we can do them serially)
	for _, rep := range p.Repairs {
		l := log.WithField("dest", rep.DestRepo.FullName)
		desc, err := marshalMetadata(rep.Metadata)
		if err != nil {
			l.Error("failed to marshal metadata: ", err)
			continue
		}

		_, _, err = giteaClient.Repositories.EditRepo(ctx, rep.DestRepo.Owner.UserName, rep.DestRepo.Name, gt.EditRepoOption{
			Description: &desc,
		})

		if err != nil {
			l.Debug("failed to write metadata: ", err)
		}
	}
}
