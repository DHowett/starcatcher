package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sync"

	log "github.com/sirupsen/logrus"
)

func Apply(ctx context.Context, p *Plan, dest Destination) {
	namespaces := intoSetFunc(p.NewMirrors, func(p *PlanItem) string {
		if p.DestName[0] != "" {
			return p.DestName[0]
		}
		return ""
	})
	failedNamespaces := make(map[string]bool)

	for ns := range maps.Keys(namespaces) {
		if !applyEnsureNamespace(ctx, ns, dest) {
			failedNamespaces[ns] = true
		}
	}

	// process repairs first (they'll be faster, so we can do them serially)
	for _, item := range p.Repairs {
		l := log.WithField("dest", item.DestRepo.FullName)
		l.Info("repairing")
		err := applyRepair(ctx, item, dest)
		if err != nil {
			l.Error("failed to repair: ", err)
		}
	}

	var wg sync.WaitGroup
	runners := 4
	pending := make(chan *PlanItem)

	for i := 0; i < runners; i++ {
		wg.Go(func() {
			for item := range pending {
				applyMirror(ctx, item, dest)
			}
		})
	}

outer:
	for _, item := range p.NewMirrors {
		if failedNamespaces[item.DestName[0]] {
			log.Warnf("Skipping %s since namespace %s failed", item.Source.Repository.GetFullName(), item.DestName[0])
			continue
		}
		select {
		case <-ctx.Done():
			log.Warn("bailing out")
			break outer
		case pending <- item:
		}
	}
	close(pending)

	wg.Wait()
}

func applyEnsureNamespace(ctx context.Context, ns string, dest Destination) bool {
	l := log.WithField("namespace", ns)
	l.Debug("ensuring namespace")
	exists := dest.HasNamespace(ctx, ns)
	if !exists {
		l.Info("creating namespace")
		err := dest.CreateNamespace(ctx, ns)
		if err != nil {
			l.Error("failed to create new namespace: ", err)
			return false
		}
	}
	return true
}

func marshalMetadata(m *MirrorMetadata) (string, error) {
	b, err := json.Marshal(m)
	return string(b), err
}

func applyRepair(ctx context.Context, item *PlanItem, dest Destination) error {
	desc, err := marshalMetadata(item.Metadata)
	if err != nil {
		return err
	}

	err = dest.SetRepoDescription(ctx, item.DestRepo.Owner.UserName, item.DestRepo.Name, desc)

	if err != nil {
		return err
	}
	return nil
}

func applyMirror(ctx context.Context, item *PlanItem, dest Destination) {
	fn := fmt.Sprintf("%s/%s", item.DestName[0], item.DestName[1])
	l := log.WithFields(log.Fields{
		"dest": fn,
		"src":  item.Source.Repository.GetFullName(),
	})

	l.Info("creating mirror")

	desc, err := marshalMetadata(item.Metadata)
	if err != nil {
		l.Error("failed to marshal metadata: ", err)
		return
	}

	err = dest.CreateMirrorRepo(ctx, item.DestName[0], item.DestName[1], item.Source.Repository.GetCloneURL(), opts.GithubPat, desc)
	if err != nil {
		l.Error("failed to create mirror: ", err)
	}
}
