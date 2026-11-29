# Basis of a container and docker engine

- Basis example to run a container with Go language (file `./main.go`)
- Manual procedure to run a container : (file `./manual-procedure.md`)

## What's a container ?

A lightweight, standalone, and executable software package that contains everything an application needs to run reliably across different computing environments.

### What's Docker ?

> Docker is an open platform for developing, shipping, and running applications. Docker enables you to separate your applications from your infrastructure so you can deliver software quickly. With Docker, you can manage your infrastructure in the same ways you manage your applications. By taking advantage of Docker's methodologies for shipping, testing, and deploying code, you can significantly reduce the delay between writing code and running it in production.

## Docker's Architecture

Docker uses a client-server architecture. The Docker client talks to the Docker daemon, which does the heavy lifting of building, running, and distributing your Docker containers. The Docker client and daemon can run on the same system, or you can connect a Docker client to a remote Docker daemon. The Docker client and daemon communicate using a REST API, over UNIX sockets or a network interface. Another Docker client is Docker Compose, that lets you work with applications consisting of a set of containers.

```mermaid
flowchart LR
    subgraph client["Client"]
        build[docker build]
        run[docker run]
        pull[docker pull]
    end
    subgraph host["Docker Host"]
        daemon[Docker Daemon]
        subgraph imagesH["Images"]
            img_redis[redis]
            img_node[node]
            img_debian[debian]
            img_etc[...]
        end
        subgraph containers["Containers"]
            ct_node[node container]
            ct_redis[redis container]
            ct_mysql[mysql container]
            ct_etc[...]
        end
    end
    subgraph registry["Registry"]
        subgraph imagesR["Images"]
            reg_nginx[nginx]
            reg_postgres[PostgreSQL]
            reg_etc[...]
        end
        subgraph extensions["Extensions"]
            ext_jfrog[JFrog]
            ext_etc[...]
        end
        subgraph plugins["Plugins"]
            plg_docker[docker]
            plg_etc[...]
        end
    end
    build --> daemon
    run --> daemon
    pull --> daemon
    daemon --> imagesH
    imagesH --> containers
    imagesR --> imagesH
    daemon --> registry
```

### The Docker daemon

The Docker daemon `dockerd` listens for `Docker API` requests and manages `Docker objects` such as **images, containers, networks, and volumes**. A daemon can also communicate with other daemons to manage Docker services.

### The Docker client

The Docker client `docker` is the primary way that many Docker users interact with Docker. When you use commands such as `docker run`, the client sends these commands to **dockerd**, which carries them out. The docker command uses the Docker API. The Docker client can communicate with more than one daemon.

### Docker Desktop

Docker Desktop is an easy-to-install application for Mac, Windows, or Linux environment that enables to build and share containerized applications and microservices. **Docker Desktop includes the Docker daemon (dockerd), the Docker client (docker), Docker Compose, Docker Content Trust, Kubernetes, and Credential Helper**.

### Docker registries

**A Docker registry stores Docker images**. Docker Hub is a public registry that anyone can use, and Docker looks for images on Docker Hub by default. Possible to run own private registry.

### Docker objects

Docker objects implie images, containers, networks, volumes, plugins, and others.

## Docker Deamon : Container runtimes

`Docker Engine or Daemon` uses `containerd called container manager or high-level runtime` for managing the container lifecycle, which includes creating, starting, and stopping containers. By default, `containerd` uses `runc as its container/low-level/OCI runtime`.

You can use any runtime that implements the `containerd shim API`. Such runtimes ship with a _containerd shim_, and you can use them without any additional configuration. See Use containerd shims.

Examples of runtimes that implement their own containerd shims include:

- Wasmtime
- gVisor
- Kata Containers

> [Container runtimes link](https://docs.docker.com/engine/daemon/alternative-runtimes/)

The containerd image store is the default storage backend for Docker Engine 29.0 and later on fresh installations. If you upgraded from an earlier version, your daemon continues using the legacy graph drivers (overlay2) until you enable the containerd image store.

### Why use the containerd image store

The `containerd image store` uses `snapshotters` to manage how image layers are stored and accessed on the filesystem. This differs from the classic graph drivers like *overlay2*.

The containerd image store enables:

- Building and storing multi-platform images locally. With classic storage drivers, you need external builders for multi-platform images.
- Working with images that include attestations (provenance, SBOM). These use image indices that the classic store doesn't support.
- Running Wasm containers. The containerd image store supports WebAssembly workloads.
- Using advanced snapshotters. containerd supports pluggable snapshotters that provide features like lazy-pulling of images (stargz) or peer-to-peer image distribution (nydus, dragonfly).

### Disk space usage

The **containerd image store** uses more disk space than the legacy storage drivers for the same images. This is because containerd stores images in both compressed and uncompressed formats, while the legacy drivers stored only the uncompressed layers.

When you pull an image, containerd keeps the compressed layers (as received from the registry) and also extracts them to disk. This dual storage means each layer occupies more space. The compressed format enables faster pulls and pushes, but requires additional disk capacity.

> [!TIP]
> **Important:** containerd uses a separate storage path from the Docker data directory. If you previously configured a custom data directory for Docker (for example, to use a different partition), containerd's storage is not automatically moved to that location. You need to configure containerd's data directory separately to avoid filling your root partition.
>
> To configure containerd's data directory, see [Configure the data directory location](https://docs.docker.com/engine/daemon/#configure-the-data-directory-location).

If disk space is constrained, consider the following:

- Regularly prune unused images with docker image prune
- Use docker system df to monitor disk usage
- Configure the data directory to use a partition with adequate space

### Lazy pulling

**With lazy pulling, containers can start before their images are fully downloaded.** Remote snapshotters fetch layer data from the registry as containers need it.

Docker Engine enables lazy pulling by default when configured to use the `nydus`, `overlaybd`, `soci`, or `stargz` snapshotter. _With other snapshotters, including the default `overlayfs`, Docker downloads all layer content before the container starts unless you explicitly enable lazy pulling._

During a lazy pull, Docker skips downloading a layer if the snapshotter can mount it remotely or already has its snapshot. Docker downloads all other layers. For example, the `stargz` snapshotter can mount `eStargz` layers remotely, but plain gzip layers must be downloaded unless their snapshots already exist.

> [See the full page here on containerd image store](https://docs.docker.com/engine/storage/containerd/)

## Open Container Initiative

The **Open Container Initiative** is an open governance structure for the express purpose of creating open industry standards around container formats and runtimes.

Established in June 2015 by Docker and other leaders in the container industry, the **OCI** currently contains three specifications: the `Runtime Specification (runtime-spec), the Image Specification (image-spec) and the Distribution Specification (distribution-spec).` The Runtime Specification outlines how to run a “filesystem bundle” that is unpacked on disk. At a high-level an OCI implementation would download an OCI Image then unpack that image into an OCI Runtime filesystem bundle. At this point the OCI Runtime Bundle would be run by an OCI Runtime.

This entire workflow should support the UX that users have come to expect from container engines like Docker and rkt: primarily, the ability to run an image with no additional arguments:

- docker run example.com/org/app:v1.0.0
- rkt run example.com/org/app,version=v1.0.0

To support this UX the OCI Image Format contains sufficient information to launch the application on the target platform (e.g. command, arguments, environment variables, etc). This specification defines how to create an OCI Image, which will generally be done by a build system, and output an [image manifest](https://github.com/opencontainers/image-spec/blob/main/manifest.md), a [filesystem (layer) serialization](https://github.com/opencontainers/image-spec/blob/main/layer.md), and an [image configuration](https://github.com/opencontainers/image-spec/blob/main/config.md). At a high level the image manifest contains metadata about the contents and dependencies of the image including the content-addressable identity of one or more filesystem serialization archives that will be unpacked to make up the final runnable filesystem. The image configuration includes information such as application arguments, environments, etc. The combination of the image manifest, image configuration, and one or more filesystem serializations is called the OCI Image.

Docker is donating its container format and runtime, runC, to the OCI to serve as the cornerstone of this new effort. It is available now at https://github.com/opencontainers/runc.

> [More on Open Containers Initiative website](https://opencontainers.org/)

### Recap

| Component | Common name | What it does |
|---|---|---|
| `docker` | CLI / client | Sends your commands to dockerd over its REST API (`/var/run/docker.sock`) |
| `dockerd` | Docker daemon / Docker Engine | The Docker API, plus builds (BuildKit), networks, volumes, Compose/Swarm features. It handles none of the container execution itself. |
| `containerd` | **High-level runtime** | Pulls and stores images, prepares the filesystem (snapshots), manages the **lifecycle**: create, start, stop, pause, delete. Its own API is gRPC. |
| `containerd-shim-runc-v2` | Shim | One per container. It is the container's parent process, keeps stdio and the exit code, and lets the container survive a restart of containerd or dockerd |
| `runc` | **Low-level runtime** (OCI runtime) | Reads an OCI *bundle* (`config.json` + rootfs), creates the namespaces and cgroups, runs the process, **then exits** |

## Docker basics

### Why Docker?

- Every app needs a set of services and libraries, which can be **incompatible** with each other (versions, dependencies) and differ between dev / test / staging / prod.
- Docker runs each app **with its dependencies** in an isolated environment: a **container**.
- Docker is **not a hypervisor**: it creates no OS per container and reuses the host's Linux kernel → light (MB), starts in under a second.
- **Docker Hub** (hub.docker.com) is the public registry of ready-made images (`mongo`, `mysql`, `redis`, `wordpress`…).
- **Image** = read-only template; **container** = a running instance of an image with its own writable layer. You build your own images with a **Dockerfile**, which replaces a written deployment guide.

### Container lifecycle

- `docker run` = pull the image if missing + create + start. Each `run` creates a **new** container.
- A stopped container is not deleted (`docker ps -a`) until `docker rm`.
- A container lives **as long as its main process**: `docker run ubuntu` exits immediately because bash has no terminal and nothing to do. A container is meant to run one task/service, not to stay up like a VM.

### Attached / detached / interactive

- By default `run` is **attached** (output in your terminal); `-d` runs it **detached** in the background.
- Containers write to stdout but don't read stdin unless you pass `-i` (keep stdin open) and `-t` (allocate a terminal) → `-it`.

### Ports

- Reaching a container by its IP is impractical: the IP changes and is only reachable from the host.
- `-p host_port:container_port` publishes the service on the host. You can run several instances on different host ports.

### Storage and volumes

- Every change made inside a container lives in its writable layer and **disappears with the container**. The next container starts clean from the image.
- To persist data (e.g. `/var/lib/mysql`), mount a directory from outside: `-v host_path:container_path` (bind mount) or `-v volume_name:container_path` (named volume, managed by Docker).

### Environment variables

- Configure a container without rebuilding the image: `-e KEY=value`. The app reads it with `System.getenv("KEY")` (Java) or `getenv('KEY')` (PHP).

### Networks

| Mode | Option | Behaviour |
|---|---|---|
| bridge (default) | *(none)* | Private network (172.17.0.0/16); reach the outside via NAT, publish ports with `-p` |
| host | `--network host` | Shares the host's network stack: no isolation, no `-p` needed |
| none | `--network none` | Loopback only, no network |

- Containers on the same network can talk by IP, or **by container name** thanks to Docker's embedded DNS.
- Name resolution only works on a **user-defined network** (`docker network create`). On the default `bridge`, containers only see each other by IP.

### Outdated vs current

Things you still find in old tutorials, and what to use today:

| Outdated / wrong | Use instead |
|---|---|
| `--link c1:alias` to connect containers | Put both on the same network: `docker network create appnet` then `--network appnet`, and use the container name as hostname |
| Embedded DNS "at `172.0.0.11`" | It's **`127.0.0.11`**, inside each container on a user-defined network |
| `docker-compose` (v1, Python) | `docker compose` (v2, CLI plugin) |
| `docker scan` | `docker scout cves <image>` |
| Package `docker-engine` (old name) | `docker-ce` from Docker's official repository |
| `mysql:5.7` and other end-of-life tags | A supported tag, e.g. `mysql:8.4`; always pin a version instead of `latest` |
| `-v` for everything | Still works, but `--mount type=bind\|volume,src=...,dst=...` is more explicit and fails if the host path is missing instead of silently creating it |

## Commands

> A container shares the kernel of the machine running `dockerd`.

### Which machine / kernel am I on?

```bash
hostname                                         # show or set the system's host name
uname -r                                         # host kernel
docker run --rm alpine uname -r                  # same kernel as the host running dockerd
docker info --format '{{.Name}} {{.KernelVersion}}'
docker context ls                                # is docker pointing at a remote daemon?
```

### Container → host process

```bash
docker run -d --name test --memory 256m --cpus 0.5 nginx
PID=$(docker inspect -f '{{.State.Pid}}' test)   # host PID of the container's PID 1
grep NSpid /proc/$PID/status                     # PID on the host and inside the container
tr '\0' ' ' < /proc/$PID/cmdline                 # command being run
sudo ls /proc/$PID/root/                         # the container's filesystem, seen from the host
```

### Namespaces

```bash
sudo ls -l /proc/$PID/ns                         # container namespaces (inode numbers)
ls -l /proc/self/ns                              # my shell's namespaces: different inodes = isolated
```

### cgroup (v2)

```bash
cat /proc/$PID/cgroup                            # 0::/system.slice/docker-<id>.scope
CG=/sys/fs/cgroup$(cut -d: -f3 /proc/$PID/cgroup)
cat $CG/memory.max                               # --memory limit (bytes)
cat $CG/memory.current                           # current memory usage
cat $CG/cpu.max                                  # "50000 100000" = --cpus 0.5
cat $CG/pids.max                                 # --pids-limit
cat $CG/cgroup.procs                             # every PID in the container
systemd-cgls                                     # cgroup tree
systemd-cgtop                                    # live usage per cgroup
```

### Runtime chain (dockerd → containerd → shim → runc)

```bash
docker run -d alpine sleep 300
ps -ef --forest | grep -B2 "sleep 300"           # containerd-shim is the container's parent (runc has exited)
ps -ef | grep -E 'dockerd|containerd' | grep -v grep
sudo ctr -n moby containers ls                   # query containerd directly ("moby" = Docker's namespace)
docker info --format '{{.DefaultRuntime}}'       # runc
```

### Everyday commands

```bash
# Images
docker pull nginx                                # download an image
docker images                                    # local images (= docker image ls)
docker rmi <image>                               # delete an image

# Lifecycle
docker run nginx                                 # attached: Ctrl+C stops it
docker run -d --name web nginx                   # detached, with a name
docker ps                                        # running containers
docker ps -a                                     # all containers, stopped included
docker stop web                                  # stop (container still exists)
docker start web                                 # restart the same container
docker rm web                                    # delete (docker rm -f = stop + delete)
docker run --rm alpine echo hi                   # delete automatically on exit

# Interact
docker run -it ubuntu bash                       # interactive shell (exit = container stops)
docker exec -it web bash                         # shell in an already running container
docker attach web                                # reattach to the main process's stdout
docker logs -f web                               # container output
docker inspect web                               # full JSON config (IP, mounts, env...)

# Ports
docker run -d -p 8089:80 nginx                   # http://192.168.56.11:8089 from the laptop

# Volumes
docker run --rm -v /srv/docker_data:/data alpine ls /data           # bind mount
docker volume create mysql_data
docker run -d -v mysql_data:/var/lib/mysql -e MYSQL_ROOT_PASSWORD=root mysql:8.4   # named volume

# Environment variables
docker run -e USER_MYSQL=root myWebApp

# Networks
docker run --network none alpine ip a            # loopback only
docker run --network host nginx                  # host network stack
docker network ls
docker network create appnet                     # user-defined bridge → DNS by name
```

### Example: MySQL + Apache on a shared network

```bash
docker network create appnet

docker run -d --name mysql_c1 --network appnet \
  -v /srv/docker_data/mysql:/var/lib/mysql \
  -e MYSQL_ROOT_PASSWORD=mypassword mysql:8.4

docker exec -it mysql_c1 mysql -uroot -p         # then: CREATE DATABASE test_db; SHOW DATABASES;

docker stop mysql_c1 && docker rm mysql_c1       # data stays in /srv/docker_data/mysql
# re-run the same docker run → test_db is still there

docker run -d --name apache_c2 --network appnet -p 80:80 \
  -v /srv/docker_data/php:/var/www/html php:8.3-apache
# PHP code reaches the DB with host "mysql_c1" (replaces the deprecated --link)
```

### Cleanup

```bash
docker rm -f test
docker image prune                               # remove dangling images
docker system df                                 # disk usage
```
