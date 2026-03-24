# cgr-dagger-demo

Small Dagger + Go example that builds a container from `cgr.dev/chainguard/wolfi-base:latest` and exports it to `image.tar`.

## What It Does

`main.go` connects to Dagger, mounts the current repository into `/app`, runs a placeholder build step:

```sh
sh -c "echo build step"
```

and then exports the resulting container to:

```sh
./image.tar
```

## Requirements

- Go 1.26+
- Dagger CLI installed
- Docker or Podman available for importing the exported tarball

## Build

From the repository root, run:

```sh
dagger run go run .
```

That will create:

```sh
image.tar
```

If you already have a Dagger engine/session available, `go run .` may also work directly, but `dagger run go run .` is the safest default.

## Import The Exported Image

### Docker

```sh
docker load -i image.tar
```

### Podman

```sh
podman load -i image.tar
```

Both commands will import the tarball into your local image store.

## Notes

- This example exports a container image tarball; it does not publish to a registry.
- The current container step is only a placeholder. Replace `echo build step` in `main.go` with your real build commands.
