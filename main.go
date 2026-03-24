package main

import (
	"context"
	"dagger.io/dagger"
)

func main() {
	ctx := context.Background()

	c, err := dagger.Connect(ctx)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	src := c.Host().Directory(".")

	ctr := c.Container().
		From("cgr.dev/chainguard/wolfi-base:latest").
		WithDirectory("/app", src).
		WithWorkdir("/app").
		WithExec([]string{"sh", "-c", "echo build step"})

	_, err = ctr.Export(ctx, "./image.tar")
	if err != nil {
		panic(err)
	}
}
