package main

import (
	"context"

	gt "gitea.dev/sdk"
)

func giteaGetAllMirrors(ctx context.Context, client *gt.Client, namespace string) ([]*gt.Repository, error) {
	_ = namespace // put Team ID in the repo options after resolving it
	opt := gt.SearchRepoOptions{
		ListOptions: gt.ListOptions{PageSize: 100},
		Type:        gt.RepoTypeMirror,
	}

	repos := make([]*gt.Repository, 0, 16)
	for {
		r, response, err := client.Repositories.SearchRepos(ctx, opt)
		if err != nil {
			return nil, err
		}

		repos = append(repos, r...)
		if response.NextPage == 0 {
			break
		}
		opt.Page = response.NextPage
	}
	return repos, nil
}

type giteaDestination struct {
	*gt.Client
}

func (d *giteaDestination) HasNamespace(ctx context.Context, ns string) bool {
	existing, _, err := d.Client.Organizations.GetOrg(ctx, ns)
	return existing != nil && err == nil
}

func (d *giteaDestination) CreateNamespace(ctx context.Context, ns string) error {
	_, _, err := d.Client.Organizations.CreateOrg(ctx, gt.CreateOrgOption{
		Name:       ns,
		Visibility: gt.VisibleTypePrivate,
	})
	return err
}

func (d *giteaDestination) SetRepoDescription(ctx context.Context, ns string, name string, description string) error {
	_, _, err := d.Client.Repositories.EditRepo(ctx, ns, name, gt.EditRepoOption{
		Description: &description,
	})
	return err
}

func (d *giteaDestination) CreateMirrorRepo(ctx context.Context, ns string, name string, cloneUrl string, sourceToken string, description string) error {
	opt := gt.MigrateRepoOption{
		RepoOwner:   ns,
		RepoName:    name,
		CloneAddr:   cloneUrl,
		Service:     gt.GitServiceGithub,
		AuthToken:   sourceToken,
		Private:     true,
		Description: description,

		Mirror:         true,
		MirrorInterval: "24h",
	}
	_, _, err := d.Client.Repositories.MigrateRepo(ctx, opt)
	return err
}
