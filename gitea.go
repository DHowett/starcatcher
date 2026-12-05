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
