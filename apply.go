package main

import (
	"context"
	"encoding/json"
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

		err = dest.SetRepoDescription(ctx, rep.DestRepo.Owner.UserName, rep.DestRepo.Name, desc)

		if err != nil {
			l.Debug("failed to write metadata: ", err)
		}
	}
}
